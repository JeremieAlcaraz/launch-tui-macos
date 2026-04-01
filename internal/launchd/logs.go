package launchd

import (
	"bufio"
	"encoding/xml"
	"fmt"
	"os"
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
	raw, err := os.ReadFile(plistPath)
	if err != nil {
		return LogPaths{}, err
	}

	var root plistLogNode
	if err := xml.Unmarshal(raw, &root); err != nil {
		return LogPaths{}, err
	}

	flat := flattenPlistStrings(root)
	paths := LogPaths{}
	for i := 0; i < len(flat)-1; i++ {
		key := flat[i]
		val := strings.TrimSpace(flat[i+1])
		switch key {
		case "StandardOutPath":
			paths.Stdout = val
		case "StandardErrorPath":
			paths.Stderr = val
		}
	}

	return paths, nil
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

func flattenPlistStrings(root plistLogNode) []string {
	out := make([]string, 0, 16)
	var walk func(plistLogNode)
	walk = func(cur plistLogNode) {
		if cur.XMLName.Local == "key" || cur.XMLName.Local == "string" {
			v := strings.TrimSpace(cur.Content)
			if v != "" {
				out = append(out, v)
			}
		}
		for _, ch := range cur.Nodes {
			walk(ch)
		}
	}
	walk(root)
	return out
}
