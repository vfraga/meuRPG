package browsererror

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strconv"
)

// The bounds of a report's numbers.
const (
	maxNgCode   = 99999
	maxMajor    = 999
	maxFrames   = 10
	maxPosition = 10_000_000
)

// olderBuild is the build of a report from a tab older than the last deploy.
const olderBuild = "older"

var errRefused = errors.New("browsererror: the report is not in the accepted shape")

// report is a report that passed every check.
type report struct {
	class, route, build, browser string
	ngCode                       *int
	major                        int
	// frames are "file:line:column"; none for an older build.
	frames []string
}

// object is a JSON object read by exact field name.
type object map[string]json.RawMessage

// UnmarshalJSON refuses what is not an object, and a key written twice: the decoder would keep the last one.
func (o *object) UnmarshalJSON(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	if open, err := decoder.Token(); err != nil || open != json.Delim('{') {
		return errRefused
	}
	read := object{}
	for decoder.More() {
		token, err := decoder.Token()
		key, isKey := token.(string)
		if _, repeated := read[key]; err != nil || !isKey || repeated {
			return errRefused
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return errRefused
		}
		read[key] = value
	}
	*o = read
	return nil
}

// only refuses a field that is not in names.
func (o object) only(names ...string) error {
	found := 0
	for _, n := range names {
		if _, has := o[n]; has {
			found++
		}
	}
	if found != len(o) {
		return errRefused
	}
	return nil
}

// field reads the required field name into v; null is not a value.
func (o object) field(name string, v any) error {
	raw, has := o[name]
	if !has || string(bytes.TrimSpace(raw)) == "null" {
		return errRefused
	}
	return json.Unmarshal(raw, v)
}

// text reads a field that must be one of the values of allowed, and gives the list's own copy of it.
func (o object) text(name string, allowed set) (string, error) {
	var v string
	if err := o.field(name, &v); err != nil {
		return "", errRefused
	}
	own, ok := allowed[v]
	if !ok {
		return "", errRefused
	}
	return own, nil
}

// number reads a field that must be a whole number from low to high.
func (o object) number(name string, low, high int) (int, error) {
	var v int
	if err := o.field(name, &v); err != nil || v < low || v > high {
		return 0, errRefused
	}
	return v, nil
}

// readReport reads exactly one JSON object with the fields of a report and nothing else.
func readReport(body []byte, lists closedLists, build webBuild) (report, error) {
	decoder := json.NewDecoder(bytes.NewReader(body))
	var o object
	if err := decoder.Decode(&o); err != nil {
		return report{}, errRefused
	}
	if _, err := decoder.Token(); err != io.EOF {
		return report{}, errRefused
	}
	if err := o.only("class", "ng_code", "route", "build", "browser", "browser_major", "frames"); err != nil {
		return report{}, err
	}
	var r report
	var classErr, routeErr, browserErr, majorErr error
	r.class, classErr = o.text("class", lists.classes)
	r.route, routeErr = o.text("route", lists.routes)
	r.browser, browserErr = o.text("browser", lists.browsers)
	r.major, majorErr = o.number("browser_major", 0, maxMajor)
	if err := errors.Join(classErr, routeErr, browserErr, majorErr, r.readNgCode(o), r.readBuild(o, build)); err != nil {
		return report{}, errRefused
	}
	return r, nil
}

func (r *report) readNgCode(o object) error {
	if _, has := o["ng_code"]; !has {
		return nil
	}
	code, err := o.number("ng_code", 1, maxNgCode)
	r.ngCode = &code
	return err
}

// readBuild reads the build and its frames. The server's own build has frames among its files; another
// build of ours is "older", and its frames, which point at files that are gone, are checked and dropped.
func (r *report) readBuild(o object, build webBuild) error {
	var name string
	if err := o.field("build", &name); err != nil || (name != build.main && !mainName.MatchString(name)) {
		return errRefused
	}
	var frames []object
	if err := o.field("frames", &frames); err != nil || len(frames) > maxFrames {
		return errRefused
	}
	current := name == build.main
	r.build = olderBuild
	if current {
		r.build = build.main
	}
	for _, f := range frames {
		var file string
		fileErr := f.field("file", &file)
		line, lineErr := f.number("line", 1, maxPosition)
		column, columnErr := f.number("column", 1, maxPosition)
		if err := errors.Join(f.only("file", "line", "column"), fileErr, lineErr, columnErr); err != nil {
			return errRefused
		}
		if !current {
			continue
		}
		own, ok := build.scripts[file]
		if !ok {
			return errRefused
		}
		r.frames = append(r.frames, own+":"+strconv.Itoa(line)+":"+strconv.Itoa(column))
	}
	return nil
}
