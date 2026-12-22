package deviceinsight

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/connect-orrery/orrery/addons/android-tv/tv/tvtest"
)

var outputs = map[string]string{
	"getprop":                "[ro.product.model]: [Smart TV]\r\n[ro.product.manufacturer]: [Example]\r\n[ro.build.version.release]: [12]\r\n[ro.board.platform]: [example-soc]\r\n[ro.product.cpu.abilist]: [armeabi-v7a,armeabi]\r\n[sys.display-size]: [3840x2160]\r\n",
	"cat /proc/meminfo":      "MemTotal:        1887436 kB\nMemFree:          100000 kB\nMemAvailable:     524288 kB\n",
	"df -k /data":            "Filesystem     1K-blocks    Used Available Use% Mounted on\n/dev/block/dm-9  10485760 5242880   4194304  56% /data\n",
	"dumpsys display":        "DisplayModeRecord{mMode={id=1, width=3840, height=2160, fps=60.000004, alternativeRefreshRates=[]}}\nDisplayModeRecord{mMode={id=2, width=1920, height=1080, fps=120.00001}}\nmSupportedHdrTypes=[2, 3, 4]\n",
	"dumpsys media.player":   "Media type 'audio/aac':\n  Decoder \"a\" supports\n    attributes: 0x1: [ encoder: 0, vendor: 1, software-only: 0, hw-accelerated: 1 ]\nMedia type 'video/av01':\n  Decoder \"sw\" supports\n    attributes: 0x0: [ encoder: 0, vendor: 0, software-only: 1, hw-accelerated: 0 ]\nMedia type 'video/hevc':\n  Decoder \"hw\" supports\n    attributes: 0xa: [ encoder: 0, vendor: 1, software-only: 0, hw-accelerated: 1 ]\nMedia type 'video/avc':\n  Decoder \"hw\" supports\n    attributes: 0xa: [\n      encoder: 0,\n      vendor: 1,\n      software-only: 0,\n      hw-accelerated: 1 ]\nMedia type 'video/vp9':\n  Encoder \"hw\" supports\n    attributes: 0xb: [\n      encoder: 1,\n      hw-accelerated: 1 ]\n",
	"dumpsys thermalservice": "Temperature{mValue=51.5, mType=0, mName=CPU, mStatus=0}\n",
	"dumpsys meminfo":        "Total PSS by process:\n    210,944K: com.example.launcher (pid 10 / activities)\n     20,480K: system (pid 2)\n\nTotal PSS by OOM adjustment:\n    99,999K: Native\n",
	"pm list packages -3":    "package:com.limelight\npackage:com.example.b\n",
	"pm list packages -s":    "package:android\n",
	"pm list packages -d":    "",
}

func TestRead(t *testing.T) {
	r, err := read(context.Background(), func(_ context.Context, command string) (string, error) {
		switch {
		case strings.HasPrefix(command, "cmd package"):
			return "priority=2 preferredOrder=0\ncom.example.launcher/.Home\n", nil
		case strings.HasPrefix(command, "for s in"):
			return "window_animation_scale=0.5\ntransition_animation_scale=null\n", nil
		}
		return outputs[command], nil
	}, func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	want := Report{
		Model: "Smart TV", Manufacturer: "Example", AndroidVersion: "12", Chip: "example-soc",
		ABIs:          []string{"armeabi-v7a", "armeabi"},
		MemoryMB:      Capacity{Total: 1843, Free: 512},
		StorageMB:     Capacity{Total: 10240, Free: 4096},
		Panel:         "3840x2160",
		DisplayModes:  []string{"3840x2160@60.00", "1920x1080@120.00"},
		HDR:           []string{"HDR10", "HLG", "HDR10+"},
		HardwareVideo: []string{"video/avc", "video/hevc"},
		Temperatures:  map[string]float64{"CPU": 51.5},
		Launcher:      "com.example.launcher",
		Animations:    map[string]string{"window_animation_scale": "0.5", "transition_animation_scale": "default"},
		UserApps:      []string{"com.example.b", "com.limelight"},
		SystemApps:    []string{"android"},
		DisabledApps:  []string{},
		TopMemory:     []ProcessMemory{{"com.example.launcher", 206}, {"system", 20}},
	}
	if !reflect.DeepEqual(r, want) {
		t.Fatalf("got  %+v\nwant %+v", r, want)
	}
}

// TestUnknownIsNotNone tells what a TV does not say apart from what it lacks.
func TestUnknownIsNotNone(t *testing.T) {
	for display, want := range map[string]string{
		"mSupportedHdrTypes=[]\n": `{"hdr":[]}`,
		"hdrCapabilities android.view.Display$HdrCapabilities@40f16308\n": `{}`,
	} {
		var r Report
		if read := parseHDR(&r, display); read != (r.HDR != nil) {
			t.Errorf("%q counts as read: %t", display, read)
		}
		if got, _ := json.Marshal(r); string(got) != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
}

func TestOnDevice(t *testing.T) {
	d := tvtest.Connect(t)
	r, err := read(context.Background(), d.Shell, d.Progress)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%+v", r)
	if r.Launcher == "" || r.MemoryMB.Total == 0 || r.StorageMB.Total == 0 || len(r.DisplayModes) == 0 || len(r.Missing) > 0 || len(r.SystemApps) == 0 || len(r.TopMemory) == 0 {
		t.Error("the report is not complete")
	}
}

func TestReadReportsWhatIsMissing(t *testing.T) {
	r, err := read(context.Background(), func(_ context.Context, command string) (string, error) {
		if command == "getprop" {
			return outputs[command], nil
		}
		return "Permission denied", errors.New("exit status 1")
	}, func(string) {})
	if err != nil || len(r.Missing) != len(sections)-1 {
		t.Fatalf("missing %v, err %v", r.Missing, err)
	}
	if _, err := read(context.Background(), func(context.Context, string) (string, error) { return "", errors.New("gone") }, func(string) {}); err == nil {
		t.Fatal("expected an error when nothing can be read")
	}
}
