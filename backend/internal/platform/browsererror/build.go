package browsererror

import (
	"os"
	"regexp"
	"strings"
)

// The app's main script, as the build names it and as index.html loads it.
var (
	mainName   = regexp.MustCompile(`^main-[A-Z0-9]{8}\.js$`)
	mainScript = regexp.MustCompile(`<script\b[^>]*\ssrc="/?(main-[A-Z0-9]{8}\.js)"`)
)

// webBuild is what the server knows of the web build it serves.
type webBuild struct {
	main string
	// scripts are the .js files at the top of the build.
	scripts set
}

// readBuild reads the build in dir; ok is false when there is none.
func readBuild(dir string) (b webBuild, ok bool) {
	if dir == "" {
		return webBuild{}, false
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return webBuild{}, false
	}
	defer func() { _ = root.Close() }()
	index, err := root.ReadFile("index.html")
	if err != nil {
		return webBuild{}, false
	}
	found := mainScript.FindSubmatch(index)
	if found == nil {
		return webBuild{}, false
	}
	top, err := root.Open(".")
	if err != nil {
		return webBuild{}, false
	}
	defer func() { _ = top.Close() }()
	entries, err := top.ReadDir(-1)
	if err != nil {
		return webBuild{}, false
	}
	b = webBuild{main: string(found[1]), scripts: set{}}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".js") {
			b.scripts[e.Name()] = e.Name()
		}
	}
	return b, true
}
