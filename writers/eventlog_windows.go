// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package writers

import (
	"errors"
	"io"
	"strings"
	"syscall"

	"golang.org/x/sys/windows/registry"
	"golang.org/x/sys/windows/svc/eventlog"
)

const (
	EventLogInfo    = eventlog.Info
	EventLogWarning = eventlog.Warning
	EventLogError   = eventlog.Error

	defaultEventID = uint32(0x4000_0001)
)

type eventlogWriter struct {
	el     *eventlog.Log
	typ    int
	eid    uint32
	closed bool
}

// NewEventLog 返回写入 eventlog 的接口
//
// t 表示以哪个类型写入 eventlog，可以以或的方式组合，比如 EventLogError | EventLogInfo；
// 如果 host 不为空，则会使用 [eventlog.OpenRemote] 打开 EventLog 否则使用 [eventlog.Open]。
// eid 如果为 0，则会使用 0x4000_0001 代替。
func NewEventLog(t int, eid uint32, source, host string) (w io.WriteCloser, err error) {
	var el *eventlog.Log
	if eid == 0 {
		eid = defaultEventID
	}

	if host != "" {
		el, err = eventlog.OpenRemote(host, source)
	} else {
		el, err = eventlog.Open(source)
	}
	if err != nil {
		return nil, err
	}

	return &eventlogWriter{
		typ: t,
		el:  el,
		eid: eid,
	}, nil
}

func (w *eventlogWriter) Write(bs []byte) (n int, err error) {
	if w.typ&EventLogInfo == EventLogInfo {
		if err = w.el.Info(w.eid, string(bs)); err != nil {
			return 0, err
		}
	}
	if w.typ&EventLogWarning == EventLogWarning {
		if err = w.el.Warning(w.eid, string(bs)); err != nil {
			return 0, err
		}
	}
	if w.typ&EventLogError == EventLogError {
		if err = w.el.Error(w.eid, string(bs)); err != nil {
			return 0, err
		}
	}

	return len(bs), nil
}

func (w *eventlogWriter) Close() error {
	if w.closed {
		return nil
	}

	w.closed = true
	return w.el.Close()
}

// EventLogInstaller EventLog 的安装对象
type EventLogInstaller struct {
	host            string
	source          string
	eventsSupported uint32
}

const validEvents = uint32(EventLogInfo | EventLogWarning | EventLogError)

// NewEventLogInstaller 声明 [EventLogInstaller]
//
// host 如果不为空，则表示访问远程服务器。
// source 为日志的名称，不能为空，也不能包含 \\ 或 /，否则 panic。
// eventsSupported 必须是 [EventLogInfo]、[EventLogWarning]、[EventLogError] 的组合且不能为 0，否则 panic。
func NewEventLogInstaller(host, source string, eventsSupported uint32) *EventLogInstaller {
	if source == "" {
		panic("参数 source 不能为空")
	}
	if strings.ContainsAny(source, `\/`) {
		panic("参数 source 不能包含 \\ 或 /")
	}
	if eventsSupported == 0 || eventsSupported&^validEvents != 0 {
		panic("参数 eventsSupported 必须是 Info/Warning/Error 的组合")
	}

	return &EventLogInstaller{
		host:            host,
		source:          source,
		eventsSupported: eventsSupported,
	}
}

// Install 执行安装程序
//
// 参数说明可参考 [eventlog.Install]。
// msgFile 为消息资源文件的路径，不能为空；远程主机时，该路径需为远程机器上的路径。
//
// NOTE: 该操作可能会需要管理员权限
func (i *EventLogInstaller) Install(msgFile string, useExpandKey bool) error {
	if msgFile == "" {
		return errors.New("参数 msgFile 不能为空")
	}

	appKey, err := i.openAppKey(true)
	if err != nil {
		return err
	}
	defer appKey.Close()

	// CreateKey 在键已存在时直接打开并覆盖，因此 Install 是幂等的。
	key, _, err := registry.CreateKey(appKey, i.source, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()

	if err := key.SetDWordValue("CustomSource", 1); err != nil {
		return err
	}
	if useExpandKey {
		err = key.SetExpandStringValue("EventMessageFile", msgFile)
	} else {
		err = key.SetStringValue("EventMessageFile", msgFile)
	}
	if err != nil {
		return err
	}
	return key.SetDWordValue("TypesSupported", i.eventsSupported)
}

// InstallAsEventCreate 执行安装程序
//
// NOTE: 该操作可能会需要管理员权限
func (i *EventLogInstaller) InstallAsEventCreate() error {
	return i.Install("%SystemRoot%\\System32\\EventCreate.exe", true)
}

// Remove 删除当前对象安装的内容
//
// NOTE: 该操作可能会需要管理员权限
func (i *EventLogInstaller) Remove() error {
	appKey, err := i.openAppKey(false)
	if errors.Is(err, registry.ErrNotExist) {
		return nil // 父键都不存在，自然没有可删除的事件源
	}
	if err != nil {
		return err
	}
	defer appKey.Close()

	// 源不存在时视为已删除
	if err := registry.DeleteKey(appKey, i.source); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

// IsInstalled 判断是否已经安装过
//
// 该操作只需要注册表的读取权限，不需要管理员权限。
func (i *EventLogInstaller) IsInstalled() (bool, error) {
	appKey, err := i.openAppKey(false)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer appKey.Close()

	k, err := registry.OpenKey(appKey, i.source, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer k.Close()

	// 进一步确认是 Install 写的，而不是手工建的残缺键
	v, _, err := k.GetIntegerValue("CustomSource")
	return err == nil && v == 1, nil
}

func (i *EventLogInstaller) isLocal() bool { return i.host == "" }

// openAppKey 返回事件源所在的 Application 键句柄
//
// create 表示当键不存在时是否创建；调用方负责关闭返回的句柄。
func (i *EventLogInstaller) openAppKey(create bool) (registry.Key, error) {
	root, needClose, err := i.rootKey()
	if err != nil {
		return registry.Key(syscall.InvalidHandle), err
	}
	if needClose {
		defer root.Close()
	}

	access := uint32(registry.QUERY_VALUE)
	if create {
		access = registry.CREATE_SUB_KEY | registry.SET_VALUE
	}

	key, err := registry.OpenKey(root, appPath, access)
	if errors.Is(err, registry.ErrNotExist) && create {
		key, _, err = registry.CreateKey(root, appPath, access)
	}
	return key, err
}

// rootKey 返回注册表的根键
//
// 本地直接返回 LOCAL_MACHINE（预定义句柄，无需关闭）；远程返回 OpenRemoteKey 的结果（需关闭）。
func (i *EventLogInstaller) rootKey() (root registry.Key, needClose bool, err error) {
	if i.isLocal() {
		return registry.LOCAL_MACHINE, false, nil
	}
	root, err = registry.OpenRemoteKey(i.host, registry.LOCAL_MACHINE)
	return root, err == nil, err
}

const appPath = "SYSTEM\\CurrentControlSet\\Services\\EventLog\\Application"

// NewWriter 根据当前对象的相关参数创建 [io.WriteCloser] 对象
func (i *EventLogInstaller) NewWriter(t int, eid uint32) (io.WriteCloser, error) {
	return NewEventLog(t, eid, i.source, i.host)
}
