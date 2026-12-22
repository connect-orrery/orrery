// Package deviceinsight is the android-tv/device-insight add-on. It reads what
// an Android TV is and how it is set up, and never changes anything.
package deviceinsight

import (
	"context"
	_ "embed"
	"errors"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/connect-orrery/orrery/drivers/adb"
	"github.com/connect-orrery/orrery/sdk"
)

// Manifest is the add-on's addon.json.
//
//go:embed addon.json
var Manifest []byte

// Handlers are the add-on's commands.
var Handlers = map[string]sdk.Handler{"report": report}

// Report describes a TV. All text in it comes from the device and is
// untrusted. Parts the device would not tell are left out and listed in Missing,
// so that an empty list means none.
type Report struct {
	Model          string   `json:"model,omitzero"`
	Manufacturer   string   `json:"manufacturer,omitzero"`
	AndroidVersion string   `json:"androidVersion,omitzero"`
	SecurityPatch  string   `json:"securityPatch,omitzero"`
	Build          string   `json:"build,omitzero"`
	Chip           string   `json:"chip,omitzero"`
	ABIs           []string `json:"abis,omitzero"`
	MemoryMB       Capacity `json:"memoryMB,omitzero"`
	StorageMB      Capacity `json:"storageMB,omitzero"`
	// Panel is the screen's own size. DisplayModes are the sizes menus are
	// drawn in, which are often smaller; video still uses the whole panel.
	Panel         string             `json:"panel,omitzero"`
	DisplayModes  []string           `json:"displayModes,omitzero"`
	HDR           []string           `json:"hdr,omitzero"`
	HardwareVideo []string           `json:"hardwareVideo,omitzero"`
	Temperatures  map[string]float64 `json:"temperatures,omitzero"`
	Launcher      string             `json:"launcher,omitzero"`
	Animations    map[string]string  `json:"animations,omitzero"`
	UserApps      []string           `json:"userApps,omitzero"`
	SystemApps    []string           `json:"systemApps,omitzero"`
	DisabledApps  []string           `json:"disabledApps,omitzero"`
	TopMemory     []ProcessMemory    `json:"topMemory,omitzero"`
	Missing       []string           `json:"missing,omitzero"`
}

// Capacity is a total and the part of it that is free.
type Capacity struct {
	Total int `json:"total"`
	Free  int `json:"free"`
}

// ProcessMemory is the memory one process uses.
type ProcessMemory struct {
	Name string `json:"name"`
	MB   int    `json:"mb"`
}

// section reads one part of the report. Its parse returns false when the
// output does not hold what it looks for.
type section struct {
	name, command string
	parse         func(r *Report, out string) bool
}

var sections = []section{
	{"system properties", "getprop", parseProperties},
	{"memory", "cat /proc/meminfo", parseMemory},
	{"storage", "df -k /data", parseStorage},
	{"display", "dumpsys display", parseDisplay},
	{"HDR", "dumpsys display", parseHDR},
	{"video decoders", "dumpsys media.player", parseDecoders},
	{"temperatures", "dumpsys thermalservice", parseTemperatures},
	{"launcher", "cmd package resolve-activity --brief -a android.intent.action.MAIN -c android.intent.category.HOME", parseLauncher},
	{"animations", "for s in window_animation_scale transition_animation_scale animator_duration_scale; do echo $s=$(settings get global $s); done", parseAnimations},
	{"user apps", "pm list packages -3", packages(func(r *Report) *[]string { return &r.UserApps })},
	{"system apps", "pm list packages -s", packages(func(r *Report) *[]string { return &r.SystemApps })},
	{"disabled apps", "pm list packages -d", packages(func(r *Report) *[]string { return &r.DisabledApps })},
	{"memory by process", "dumpsys meminfo", parseProcesses},
}

func report(ctx context.Context, req sdk.Request, progress func(string)) (any, error) {
	if req.Device == nil || req.Device.Address == "" {
		return nil, errors.New("no device address was given")
	}
	progress("Connecting to " + req.Device.Name)
	d, err := adb.Connect(ctx, req.Device.Address, func() {
		progress("Accept the debugging prompt on " + req.Device.Name)
	})
	if err != nil {
		return nil, err
	}
	defer d.Close()
	return read(ctx, d.Shell, progress)
}

func read(ctx context.Context, shell func(context.Context, string) (string, error), progress func(string)) (Report, error) {
	var r Report
	for _, s := range sections {
		progress("Reading " + s.name)
		out, err := shell(ctx, s.command)
		if ctx.Err() != nil {
			return r, ctx.Err()
		}
		if err != nil || !s.parse(&r, strings.ReplaceAll(out, "\r", "")) {
			r.Missing = append(r.Missing, s.name)
		}
	}
	if len(r.Missing) == len(sections) {
		return r, errors.New("the device answered, but none of its details could be read")
	}
	return r, nil
}

var propertyLine = regexp.MustCompile(`(?m)^\[(.+?)\]: \[(.*)\]$`)

func parseProperties(r *Report, out string) bool {
	props := map[string]string{}
	for _, m := range propertyLine.FindAllStringSubmatch(out, -1) {
		props[m[1]] = m[2]
	}
	first := func(names ...string) string {
		for _, n := range names {
			if props[n] != "" {
				return props[n]
			}
		}
		return ""
	}
	r.Model = first("ro.product.model")
	r.Manufacturer = first("ro.product.manufacturer")
	r.AndroidVersion = first("ro.build.version.release")
	r.SecurityPatch = first("ro.build.version.security_patch")
	r.Build = first("ro.build.display.id")
	r.Chip = strings.TrimSpace(first("ro.soc.manufacturer") + " " + first("ro.soc.model", "ro.board.platform", "ro.hardware"))
	r.Panel = first("vendor.display-size", "sys.display-size")
	if abis := first("ro.product.cpu.abilist"); abis != "" {
		r.ABIs = strings.Split(abis, ",")
	}
	return r.Model != ""
}

var memoryLine = regexp.MustCompile(`(?m)^(MemTotal|MemAvailable):\s+(\d+) kB`)

func parseMemory(r *Report, out string) bool {
	for _, m := range memoryLine.FindAllStringSubmatch(out, -1) {
		mb := atoi(m[2]) / 1024
		if m[1] == "MemTotal" {
			r.MemoryMB.Total = mb
		} else {
			r.MemoryMB.Free = mb
		}
	}
	return r.MemoryMB.Total > 0
}

func parseStorage(r *Report, out string) bool {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	fields := strings.Fields(lines[len(lines)-1])
	if len(fields) < 4 {
		return false
	}
	r.StorageMB = Capacity{Total: atoi(fields[1]) / 1024, Free: atoi(fields[3]) / 1024}
	return r.StorageMB.Total > 0
}

var (
	displayMode = regexp.MustCompile(`width=(\d+), height=(\d+), fps=([\d.]+)`)
	hdrTypes    = regexp.MustCompile(`mSupportedHdrTypes=\[([\d, ]*)\]`)
	hdrNames    = map[string]string{"1": "Dolby Vision", "2": "HDR10", "3": "HLG", "4": "HDR10+"}
)

func parseDisplay(r *Report, out string) bool {
	for _, m := range displayMode.FindAllStringSubmatch(out, -1) {
		fps, _ := strconv.ParseFloat(m[3], 64)
		mode := m[1] + "x" + m[2] + "@" + strconv.FormatFloat(fps, 'f', 2, 64)
		if !slices.Contains(r.DisplayModes, mode) {
			r.DisplayModes = append(r.DisplayModes, mode)
		}
	}
	return len(r.DisplayModes) > 0
}

// parseHDR lists what the screen can show. Older versions of Android do not say.
func parseHDR(r *Report, out string) bool {
	found := hdrTypes.FindAllStringSubmatch(out, -1)
	if found == nil {
		return false
	}
	r.HDR = []string{}
	for _, m := range found {
		for id := range strings.SplitSeq(m[1], ",") {
			if name := hdrNames[strings.TrimSpace(id)]; name != "" && !slices.Contains(r.HDR, name) {
				r.HDR = append(r.HDR, name)
			}
		}
	}
	return true
}

var (
	mediaType     = regexp.MustCompile(`^Media type '(video/[^']+)'`)
	codecProperty = regexp.MustCompile(`(encoder|hw-accelerated): ([01])`)
)

// parseDecoders lists the video types the device decodes in hardware.
func parseDecoders(r *Report, out string) bool {
	found := map[string]bool{}
	current, decoder := "", false
	for line := range strings.Lines(out) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Media type '") {
			current = ""
			if m := mediaType.FindStringSubmatch(line); m != nil {
				current = m[1]
			}
			continue
		}
		// A codec's properties are on one line or on several, with encoder
		// before hw-accelerated.
		for _, m := range codecProperty.FindAllStringSubmatch(line, -1) {
			if m[1] == "encoder" {
				decoder = m[2] == "0"
			} else if m[2] == "1" && decoder && current != "" {
				found[current] = true
			}
		}
	}
	r.HardwareVideo = slices.Sorted(maps.Keys(found))
	return len(found) > 0
}

var temperature = regexp.MustCompile(`Temperature\{mValue=([\d.]+), mType=-?\d+, mName=([^,]+)`)

func parseTemperatures(r *Report, out string) bool {
	for _, m := range temperature.FindAllStringSubmatch(out, -1) {
		if v, err := strconv.ParseFloat(m[1], 64); err == nil && v > 0 {
			if r.Temperatures == nil {
				r.Temperatures = map[string]float64{}
			}
			r.Temperatures[m[2]] = v
		}
	}
	return len(r.Temperatures) > 0
}

func parseLauncher(r *Report, out string) bool {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	// Android itself answers when it would ask which home screen to use.
	if name, _, ok := strings.Cut(strings.TrimSpace(lines[len(lines)-1]), "/"); ok && name != "android" {
		r.Launcher = name
	}
	return r.Launcher != ""
}

func parseAnimations(r *Report, out string) bool {
	r.Animations = map[string]string{}
	for line := range strings.Lines(out) {
		if name, value, ok := strings.Cut(strings.TrimSpace(line), "="); ok {
			if value == "null" {
				value = "default"
			}
			r.Animations[name] = value
		}
	}
	return len(r.Animations) > 0
}

// packages parses a package list. An empty one is a valid answer.
func packages(field func(*Report) *[]string) func(*Report, string) bool {
	return func(r *Report, out string) bool {
		names := []string{}
		for line := range strings.Lines(out) {
			if name, ok := strings.CutPrefix(strings.TrimSpace(line), "package:"); ok {
				names = append(names, name)
			}
		}
		slices.Sort(names)
		*field(r) = names
		return len(names) > 0 || strings.TrimSpace(out) == ""
	}
}

var processLine = regexp.MustCompile(`^([\d,]+)K: (\S+) \(pid`)

const topProcesses = 15

func parseProcesses(r *Report, out string) bool {
	_, list, _ := strings.Cut(out, "Total PSS by process:")
	list, _, _ = strings.Cut(list, "\n\n")
	for line := range strings.Lines(list) {
		m := processLine.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil || len(r.TopMemory) == topProcesses {
			continue
		}
		r.TopMemory = append(r.TopMemory, ProcessMemory{Name: m[2], MB: atoi(strings.ReplaceAll(m[1], ",", "")) / 1024})
	}
	return len(r.TopMemory) > 0
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
