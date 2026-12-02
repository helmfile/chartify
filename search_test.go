package chartify

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSearchFileOptsMatches(t *testing.T) {
	manifests := SearchFileOpts{fileType: []string{"yaml", "yml"}}
	templates := SearchFileOpts{fileType: []string{"gotmpl"}}

	cases := []struct {
		name string
		opts SearchFileOpts
		path string
		sep  string
		want bool
	}{
		{"unix manifest", manifests, "/tmp/chartify123/default/release/00_namespaces.yaml", "/", true},
		{"unix template", templates, "/tmp/chartify123/default/release/00_namespaces.yaml.gotmpl", "/", true},
		{"unix other file", manifests, "/tmp/chartify123/default/release/README.md", "/", false},
		// Walk on Windows gives backslashes: these were never matched, so manifest directories
		// produced charts without templates (an empty render).
		{"windows manifest", manifests, `C:\Users\me\AppData\Local\Temp\chartify123\default\release\00_namespaces.yaml`, `\`, true},
		{"windows template", templates, `C:\Users\me\AppData\Local\Temp\chartify123\default\release\00_namespaces.yaml.gotmpl`, `\`, true},
		{"windows other file", manifests, `C:\Users\me\AppData\Local\Temp\chartify123\default\release\README.md`, `\`, false},
		{"windows sub path", SearchFileOpts{matchSubPath: "templates", fileType: []string{"yaml"}}, `C:\tmp\chart\templates\cm.yaml`, `\`, true},
		{"windows sub path missing", SearchFileOpts{matchSubPath: "templates", fileType: []string{"yaml"}}, `C:\tmp\chart\crds\cm.yaml`, `\`, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.want, c.opts.matches(c.path, c.sep), "matches(%q, %q)", c.path, c.sep)
		})
	}
}

func TestSearchFilesFindsManifests(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"a.yaml", "b.yml", "c.yaml.gotmpl", "README.md", filepath.Join("sub", "d.yaml")} {
		p := filepath.Join(dir, f)
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0755))
		require.NoError(t, os.WriteFile(p, []byte("x: 1\n"), 0644))
	}

	r := New()
	files, err := r.SearchFiles(SearchFileOpts{basePath: dir, fileType: []string{"yaml", "yml"}})
	require.NoError(t, err)

	relPaths := make([]string, 0, len(files))
	for _, f := range files {
		rel, err := filepath.Rel(dir, f)
		require.NoError(t, err)
		relPaths = append(relPaths, rel)
	}
	sort.Strings(relPaths)

	require.Equal(t, []string{"a.yaml", "b.yml", filepath.Join("sub", "d.yaml")}, relPaths)
}
