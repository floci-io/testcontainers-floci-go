package flociaws

import (
	"github.com/testcontainers/testcontainers-go"
	"slices"
	"strings"
)

// setServiceFile replaces only the file owned by this service. Readers are made
// afresh for each request so repeated starts never reuse an exhausted stream.
func (c *FlociContainer) setServiceFile(service string, enabled bool, path, content string) {
	if c.serviceFiles == nil {
		c.serviceFiles = map[string]map[string]string{}
	}
	delete(c.serviceFiles, service)
	if enabled && path != "" && content != "" {
		c.serviceFiles[service] = map[string]string{path: content}
	}
}
func (c *FlociContainer) files() []testcontainers.ContainerFile {
	var out []testcontainers.ContainerFile
	keys := make([]string, 0, len(c.serviceFiles))
	for key := range c.serviceFiles {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		for path, body := range c.serviceFiles[key] {
			out = append(out, testcontainers.ContainerFile{Reader: strings.NewReader(body), ContainerFilePath: path, FileMode: 0644})
		}
	}
	return out
}
