package systemproxy

import (
	"errors"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

type systemProxy struct{}

const internetSettings = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`

func (systemProxy) Read() (proxyState, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, internetSettings, registry.QUERY_VALUE)
	if err != nil {
		return nil, err
	}
	defer key.Close()
	s := proxyState{}
	for _, name := range []string{"ProxyEnable", "ProxyServer", "ProxyOverride", "AutoConfigURL"} {
		v := proxyValue{}
		if name == "ProxyEnable" {
			n, _, e := key.GetIntegerValue(name)
			err = e
			v.Number = uint32(n)
		} else {
			v.Text, _, err = key.GetStringValue(name)
		}
		if err != nil && !errors.Is(err, registry.ErrNotExist) {
			return nil, err
		}
		v.Exists = err == nil
		s[name] = v
	}
	return s, nil
}

func (systemProxy) Write(s proxyState) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, internetSettings, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	for name, v := range s {
		if !v.Exists {
			err = key.DeleteValue(name)
			if errors.Is(err, registry.ErrNotExist) {
				err = nil
			}
		} else if name == "ProxyEnable" {
			err = key.SetDWordValue(name, v.Number)
		} else {
			err = key.SetStringValue(name, v.Text)
		}
		if err != nil {
			return err
		}
	}
	proc := windows.NewLazySystemDLL("wininet.dll").NewProc("InternetSetOptionW")
	for _, option := range []uintptr{39, 37} {
		ok, _, e := proc.Call(0, option, 0, 0)
		if ok == 0 {
			return e
		}
	}
	return nil
}
