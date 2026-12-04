package profile

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"gopkg.in/yaml.v3"
)

// +rules is a client-side prepend directive, consumed before passing YAML to Mihomo.
func overrideRules(text string) ([]string, error) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	var doc yaml.Node
	decoder := yaml.NewDecoder(strings.NewReader(text))
	if err := decoder.Decode(&doc); err != nil {
		return nil, fmt.Errorf("覆写 YAML 解析失败：%w", err)
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, errors.New("覆写需要包含 +rules 的 YAML 对象")
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, errors.New("覆写只能包含一个 YAML 文档")
	}
	var rules []string
	seen := false
	root := doc.Content[0]
	for i := 0; i < len(root.Content); i += 2 {
		key, value := root.Content[i], root.Content[i+1]
		if key.Value != "+rules" {
			return nil, fmt.Errorf("不支持的覆写项：%s（当前支持 +rules）", key.Value)
		}
		if seen {
			return nil, errors.New("覆写中 +rules 不能重复")
		}
		seen = true
		if value.Kind != yaml.SequenceNode {
			return nil, errors.New("+rules 必须是规则字符串列表")
		}
		for _, rule := range value.Content {
			if rule.Kind != yaml.ScalarNode || rule.Tag != "!!str" || strings.TrimSpace(rule.Value) == "" {
				return nil, errors.New("+rules 中的每一项必须是非空规则字符串")
			}
			rules = append(rules, strings.TrimSpace(rule.Value))
		}
	}
	return rules, nil
}

func prependRules(mapping *yaml.Node, text string) error {
	rules, err := overrideRules(text)
	if err != nil || len(rules) == 0 {
		return err
	}
	index := -1
	var original *yaml.Node
	for i := 0; i < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == "rules" {
			index = i + 1
			original = mapping.Content[index]
			break
		}
	}
	if original != nil && original.Kind == yaml.AliasNode {
		original = original.Alias
	}
	merged := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	for _, rule := range rules {
		merged.Content = append(merged.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: rule})
	}
	if original != nil && original.Tag != "!!null" {
		if original.Kind != yaml.SequenceNode {
			return errors.New("订阅的 rules 必须是规则列表")
		}
		merged.Content = append(merged.Content, original.Content...)
	}
	if index >= 0 {
		mapping.Content[index] = merged
	} else {
		mapping.Content = append(mapping.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "rules"}, merged)
	}
	return nil
}
