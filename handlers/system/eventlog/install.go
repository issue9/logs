// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build windows

package eventlog

import (
	"errors"
	"strings"
	"syscall"

	"golang.org/x/sys/windows/registry"
	"golang.org/x/sys/windows/svc/eventlog"

	"github.com/issue9/logs/v8"
)

// Installer EventLog 的安装对象
type Installer struct {
	host            string
	source          string
	eventsSupported uint32
}

const validEvents = uint32(eventlog.Info | eventlog.Warning | eventlog.Error)

// NewEventLogInstaller 声明 [Installer]
//
// host 如果不为空，则表示访问远程服务器。
// source 为日志的名称，不能为空，也不能包含 \\ 或 /，否则 panic。
// eventsSupported 必须是 [EventLogInfo]、[EventLogWarning]、[EventLogError] 的组合且不能为 0，否则 panic。
func NewEventLogInstaller(host, source string, eventsSupported uint32) *Installer {
	if source == "" {
		panic("参数 source 不能为空")
	}
	if strings.ContainsAny(source, `\/`) {
		panic("参数 source 不能包含 \\ 或 /")
	}
	if eventsSupported == 0 || eventsSupported&^validEvents != 0 {
		panic("参数 eventsSupported 必须是 Info/Warning/Error 的组合")
	}

	return &Installer{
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
func (i *Installer) Install(msgFile string, useExpandKey bool) error {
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
func (i *Installer) InstallAsEventCreate() error {
	return i.Install("%SystemRoot%\\System32\\EventCreate.exe", true)
}

// Remove 删除当前对象安装的内容
//
// NOTE: 该操作可能会需要管理员权限
func (i *Installer) Remove() error {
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
func (i *Installer) IsInstalled() (bool, error) {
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

func (i *Installer) isLocal() bool { return i.host == "" }

// openAppKey 返回事件源所在的 Application 键句柄
//
// create 表示当键不存在时是否创建；调用方负责关闭返回的句柄。
func (i *Installer) openAppKey(create bool) (registry.Key, error) {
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
func (i *Installer) rootKey() (root registry.Key, needClose bool, err error) {
	if i.isLocal() {
		return registry.LOCAL_MACHINE, false, nil
	}
	root, err = registry.OpenRemoteKey(i.host, registry.LOCAL_MACHINE)
	return root, err == nil, err
}

const appPath = "SYSTEM\\CurrentControlSet\\Services\\EventLog\\Application"

// NewWriter 根据当前对象的相关参数创建 [logs.Handler] 对象
func (i *Installer) NewWriter(eid uint32, timeLayout string) (logs.Handler, error) {
	return New(eid, timeLayout, i.source, i.host)
}
