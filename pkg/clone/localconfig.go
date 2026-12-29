package clone

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"go.yaml.in/yaml/v3"
)

// localConfigRegex matches the local override files DDEV loads and gitignores.
var localConfigRegex = regexp.MustCompile(`^config(\..+)?\.local\.ya?ml$`)

// copyLocalConfigs carries local DDEV override files from the source into the
// clone. Existing clone files are kept. Any name or host port keys outside
// config.local.yaml are rewritten so they cannot override the clone identity.
func copyLocalConfigs(srcDir, dstDir string, overrides configLocalOverrides) error {
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", srcDir, err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !localConfigRegex.MatchString(name) {
			continue
		}
		dst := filepath.Join(dstDir, name)
		if _, err := os.Stat(dst); os.IsNotExist(err) {
			if err := copyFile(filepath.Join(srcDir, name), dst); err != nil {
				return err
			}
			fmt.Printf("  Copying .ddev/%s...\n", name)
		} else if err != nil {
			return err
		}
		if name == "config.local.yaml" {
			continue
		}
		if err := rewriteCloneIdentity(dst, overrides); err != nil {
			return err
		}
	}
	return nil
}

func copyFile(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("failed to stat %s: %w", src, err)
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", src, err)
	}
	if err := os.WriteFile(dst, data, info.Mode().Perm()); err != nil {
		return fmt.Errorf("failed to write %s: %w", dst, err)
	}
	return nil
}

// rewriteCloneIdentity replaces existing name and host port keys with the
// clone's values, leaving files without those keys untouched.
func rewriteCloneIdentity(path string, overrides configLocalOverrides) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", path, err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("failed to parse %s: %w", path, err)
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 {
		return nil
	}
	mapping := doc.Content[0]
	if mapping.Kind != yaml.MappingNode {
		return nil
	}

	values := map[string]string{
		"name":                overrides.Name,
		"host_db_port":        overrides.HostDBPort,
		"host_https_port":     overrides.HostHTTPSPort,
		"host_webserver_port": overrides.HostWebserverPort,
		"host_mailpit_port":   overrides.HostMailpitPort,
	}
	changed := false
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if value, ok := values[mapping.Content[i].Value]; ok && value != "" {
			node := mapping.Content[i+1]
			node.Kind = yaml.ScalarNode
			node.Tag = "!!str"
			node.Value = value
			node.Content = nil
			changed = true
		}
	}
	if !changed {
		return nil
	}
	out, err := yaml.Marshal(&doc)
	if err != nil {
		return fmt.Errorf("failed to marshal %s: %w", path, err)
	}
	return os.WriteFile(path, out, 0600)
}
