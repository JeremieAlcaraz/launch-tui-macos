package launchd

import (
	"encoding/xml"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var errLabelNotFound = errors.New("label not found in plist")

type plistNode struct {
	XMLName xml.Name
	Content string      `xml:",chardata"`
	Nodes   []plistNode `xml:",any"`
}

func DefaultDiscoveryPaths() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	return []string{
		filepath.Join(home, "Library", "LaunchAgents"),
		filepath.Join(string(filepath.Separator), "Library", "LaunchAgents"),
		filepath.Join(string(filepath.Separator), "Library", "LaunchDaemons"),
	}, nil
}

func DiscoverSystemServices() ([]Service, error) {
	paths, err := DefaultDiscoveryPaths()
	if err != nil {
		return nil, err
	}
	return DiscoverServices(paths)
}

func DiscoverServices(paths []string) ([]Service, error) {
	services := make([]Service, 0, 256)

	for _, root := range paths {
		entries, err := os.ReadDir(root)
		if err != nil {
			if os.IsNotExist(err) || os.IsPermission(err) {
				continue
			}
			return nil, err
		}

		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".plist") {
				continue
			}

			plistPath := filepath.Join(root, entry.Name())
			label, err := parsePlistLabel(plistPath)
			if err != nil {
				label = strings.TrimSuffix(entry.Name(), ".plist")
			}

			services = append(services, Service{
				Label:     label,
				PlistPath: plistPath,
				Type:      inferServiceTypeFromPath(root),
				Status:    StatusUnknown,
			})
		}
	}

	sort.SliceStable(services, func(i, j int) bool {
		if services[i].Label == services[j].Label {
			return services[i].PlistPath < services[j].PlistPath
		}
		return services[i].Label < services[j].Label
	})

	return services, nil
}

func inferServiceTypeFromPath(path string) ServiceType {
	if strings.Contains(path, "LaunchDaemons") {
		return ServiceTypeDaemon
	}
	return ServiceTypeAgent
}

func parsePlistLabel(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	var root plistNode
	if err := xml.Unmarshal(raw, &root); err != nil {
		return "", err
	}

	stringsInOrder := flattenStrings(root)
	for i := 0; i < len(stringsInOrder)-1; i++ {
		if stringsInOrder[i] == "Label" {
			label := strings.TrimSpace(stringsInOrder[i+1])
			if label != "" {
				return label, nil
			}
		}
	}

	return "", errLabelNotFound
}

func flattenStrings(node plistNode) []string {
	out := make([]string, 0, 16)
	var walk func(plistNode)
	walk = func(cur plistNode) {
		if cur.XMLName.Local == "key" || cur.XMLName.Local == "string" {
			v := strings.TrimSpace(cur.Content)
			if v != "" {
				out = append(out, v)
			}
		}
		for _, child := range cur.Nodes {
			walk(child)
		}
	}
	walk(node)
	return out
}
