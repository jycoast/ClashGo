package profile

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"gopkg.in/yaml.v3"
)

func RuntimeConfig(raw []byte, port int) ([]byte, error) {
	return RuntimeConfigWithOverride(raw, port, "")
}

func RuntimeConfigWithOverride(raw []byte, port int, override string) ([]byte, error) {
	if port < 1024 || port > 65535 {
		return nil, errors.New("代理端口必须在 1024–65535 之间")
	}
	var root yaml.Node
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(&root); err != nil {
		return nil, fmt.Errorf("YAML 解析失败：%w", err)
	}
	if len(root.Content) != 1 || root.Content[0].Kind != yaml.MappingNode {
		return nil, errors.New("需要 Clash / Mihomo YAML 配置")
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, errors.New("配置只能包含一个 YAML 文档")
	}
	mapping := root.Content[0]
	overrides := map[string]any{"mixed-port": port, "port": 0, "socks-port": 0, "redir-port": 0, "tproxy-port": 0, "allow-lan": false, "bind-address": "127.0.0.1", "authentication": []string{}, "external-controller": "", "secret": "", "external-controller-tls": "", "external-controller-unix": "", "external-controller-pipe": "", "external-ui": "", "external-ui-url": "", "external-ui-name": "", "listeners": nil, "tunnels": nil, "ss-config": "", "vmess-config": "", "tuic-server": map[string]any{"enable": false}, "iptables": map[string]any{"enable": false}, "ntp": map[string]any{"enable": false}, "geo-auto-update": false, "tun": map[string]any{"enable": false}}
	seen := map[string]bool{}
	for i := 0; i < len(mapping.Content); i += 2 {
		key := mapping.Content[i].Value
		if seen[key] {
			return nil, fmt.Errorf("重复配置项：%s", key)
		}
		seen[key] = true
		if key == "<<" {
			return nil, errors.New("首版不支持 YAML 顶层合并键，请展开后导入")
		}
		if v, ok := overrides[key]; ok {
			var n yaml.Node
			if err := n.Encode(v); err != nil {
				return nil, err
			}
			mapping.Content[i+1] = &n
			delete(overrides, key)
		}
	}
	for key, v := range overrides {
		var n yaml.Node
		if err := n.Encode(v); err != nil {
			return nil, err
		}
		mapping.Content = append(mapping.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, &n)
	}
	if err := prependRules(mapping, override); err != nil {
		return nil, err
	}
	return yaml.Marshal(&root)
}
