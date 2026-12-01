package deej

import (
	"bytes"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// settingsPayload is the JSON shape exchanged with the settings page
type settingsPayload struct {
	SliderMapping map[string][]string `json:"slider_mapping"`
	InvertSliders bool                `json:"invert_sliders"`
	COMPort       string              `json:"com_port"`
	BaudRate      int                 `json:"baud_rate"`
	NoiseLevel    string              `json:"noise_reduction"`
	GameDevices   []string            `json:"game_devices"`
	GamePaths     []string            `json:"game_paths"`
	GameExclude   []string            `json:"game_exclude"`
	RouteTarget   string              `json:"route_target_device"`
}

// validate normalizes the payload in place and returns an error describing the first problem found
func (p *settingsPayload) validate() error {
	p.COMPort = strings.TrimSpace(p.COMPort)
	if p.COMPort == "" {
		return fmt.Errorf("COM port must not be empty")
	}

	if p.BaudRate <= 0 {
		return fmt.Errorf("baud rate must be a positive number")
	}

	switch p.NoiseLevel {
	case "low", "default", "high":
	default:
		return fmt.Errorf("noise reduction must be low, default or high")
	}

	mapping := map[string][]string{}
	for key, targets := range p.SliderMapping {
		index, err := strconv.Atoi(strings.TrimSpace(key))
		if err != nil || index < 0 {
			return fmt.Errorf("invalid slider index %q", key)
		}

		cleaned := cleanList(targets)
		if len(cleaned) == 0 {
			continue // sliders without targets are simply left out
		}

		mapping[strconv.Itoa(index)] = cleaned
	}
	p.SliderMapping = mapping

	p.GameDevices = cleanList(p.GameDevices)
	p.GamePaths = cleanList(p.GamePaths)
	p.GameExclude = cleanList(p.GameExclude)
	p.RouteTarget = strings.TrimSpace(p.RouteTarget)

	return nil
}

func cleanList(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			result = append(result, value)
		}
	}

	return result
}

// applySettingsToYAML rewrites the known keys of an existing config document while leaving
// comments and unknown keys untouched
func applySettingsToYAML(data []byte, p *settingsPayload) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if doc.Kind == 0 {
		doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}}
	}

	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("config root is not a mapping")
	}

	setNode(root, configKeySliderMapping, sliderMappingNode(p.SliderMapping))
	setNode(root, configKeyInvertSliders, scalarNode("!!bool", strconv.FormatBool(p.InvertSliders)))
	setNode(root, configKeyCOMPort, scalarNode("!!str", p.COMPort))
	setNode(root, configKeyBaudRate, scalarNode("!!int", strconv.Itoa(p.BaudRate)))
	setNode(root, configKeyNoiseReductionLevel, scalarNode("!!str", p.NoiseLevel))

	setNestedNode(root, configKeyGameDevices, listNode(p.GameDevices))
	setNestedNode(root, configKeyGamePaths, listNode(p.GamePaths))
	setNestedNode(root, configKeyGameExclude, listNode(p.GameExclude))
	setNestedNode(root, configKeyRouteTargetDevice, scalarNode("!!str", p.RouteTarget))

	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2)

	if err := encoder.Encode(&doc); err != nil {
		return nil, fmt.Errorf("encode config: %w", err)
	}

	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("encode config: %w", err)
	}

	return buf.Bytes(), nil
}

func scalarNode(tag string, value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Value: value}
}

func listNode(values []string) *yaml.Node {
	node := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	for _, value := range values {
		node.Content = append(node.Content, scalarNode("!!str", value))
	}

	return node
}

func sliderMappingNode(mapping map[string][]string) *yaml.Node {
	node := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}

	indexes := make([]int, 0, len(mapping))
	for key := range mapping {
		index, _ := strconv.Atoi(key)
		indexes = append(indexes, index)
	}
	sort.Ints(indexes)

	for _, index := range indexes {
		targets := mapping[strconv.Itoa(index)]

		var value *yaml.Node
		if len(targets) == 1 {
			value = scalarNode("!!str", targets[0])
		} else {
			value = listNode(targets)
		}

		node.Content = append(node.Content, scalarNode("!!int", strconv.Itoa(index)), value)
	}

	return node
}

// setNode replaces the value of a top-level key, appending the key when it doesn't exist yet.
// the key node (and with it any comment above it) is kept
func setNode(mapping *yaml.Node, key string, value *yaml.Node) {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			value.HeadComment = mapping.Content[i+1].HeadComment
			value.LineComment = mapping.Content[i+1].LineComment
			mapping.Content[i+1] = value

			return
		}
	}

	mapping.Content = append(mapping.Content, scalarNode("!!str", key), value)
}

// setNestedNode handles dotted keys like "game_detection.devices"
func setNestedNode(root *yaml.Node, dottedKey string, value *yaml.Node) {
	parts := strings.SplitN(dottedKey, ".", 2)
	parent, child := parts[0], parts[1]

	var section *yaml.Node
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value == parent && root.Content[i+1].Kind == yaml.MappingNode {
			section = root.Content[i+1]
			break
		}
	}

	if section == nil {
		section = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		setNode(root, parent, section)
	}

	setNode(section, child, value)
}
