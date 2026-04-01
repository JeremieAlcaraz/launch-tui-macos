package launchd

import (
	"bufio"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type LogPaths struct {
	Stdout string
	Stderr string
}

type plistLogNode struct {
	XMLName xml.Name
	Content string        `xml:",chardata"`
	Nodes   []plistLogNode `xml:",any"`
}

func ReadLogPaths(plistPath string) (LogPaths, error) {
	root, err := readPlistNode(plistPath)
	if err != nil {
		return LogPaths{}, err
	}

	return LogPaths{
		Stdout: findStringForKey(root, "StandardOutPath"),
		Stderr: findStringForKey(root, "StandardErrorPath"),
	}, nil
}

func ReadProgramArguments(plistPath string) ([]string, error) {
	root, err := readPlistNode(plistPath)
	if err != nil {
		return nil, err
	}

	return findArrayForKey(root, "ProgramArguments"), nil
}

func InferSourceFromArgs(args []string) string {
	for _, arg := range args {
		if strings.HasPrefix(arg, "/") {
			if strings.HasPrefix(arg, "/bin/") || strings.HasPrefix(arg, "/usr/") || strings.HasPrefix(arg, "/System/") {
				continue
			}
			return filepath.Dir(arg)
		}
	}
	return ""
}

func TailLines(path string, n int) ([]string, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("empty log path")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	lines := make([]string, 0, 128)
	s := bufio.NewScanner(f)
	for s.Scan() {
		lines = append(lines, s.Text())
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	if len(lines) <= n {
		return lines, nil
	}
	return lines[len(lines)-n:], nil
}

func readPlistNode(plistPath string) (plistLogNode, error) {
	raw, err := os.ReadFile(plistPath)
	if err != nil {
		return plistLogNode{}, err
	}

	var root plistLogNode
	if err := xml.Unmarshal(raw, &root); err != nil {
		return plistLogNode{}, err
	}
	return root, nil
}

func findStringForKey(root plistLogNode, key string) string {
	var walk func(plistLogNode) string
	walk = func(node plistLogNode) string {
		if node.XMLName.Local == "dict" {
			for i := 0; i < len(node.Nodes)-1; i++ {
				if node.Nodes[i].XMLName.Local == "key" && strings.TrimSpace(node.Nodes[i].Content) == key {
					next := node.Nodes[i+1]
					if next.XMLName.Local == "string" {
						return strings.TrimSpace(next.Content)
					}
				}
			}
		}
		for _, ch := range node.Nodes {
			if val := walk(ch); val != "" {
				return val
			}
		}
		return ""
	}
	return walk(root)
}

func findArrayForKey(root plistLogNode, key string) []string {
	var walk func(plistLogNode) []string
	walk = func(node plistLogNode) []string {
		if node.XMLName.Local == "dict" {
			for i := 0; i < len(node.Nodes)-1; i++ {
				if node.Nodes[i].XMLName.Local == "key" && strings.TrimSpace(node.Nodes[i].Content) == key {
					next := node.Nodes[i+1]
					if next.XMLName.Local == "array" {
						return collectStringNodes(next)
					}
				}
			}
		}
		for _, ch := range node.Nodes {
			if vals := walk(ch); len(vals) > 0 {
				return vals
			}
		}
		return nil
	}
	return walk(root)
}

func collectStringNodes(node plistLogNode) []string {
	out := make([]string, 0, 8)
	for _, ch := range node.Nodes {
		if ch.XMLName.Local == "string" {
			val := strings.TrimSpace(ch.Content)
			if val != "" {
				out = append(out, val)
			}
			continue
		}
		out = append(out, collectStringNodes(ch)...)
	}
	return out
}
