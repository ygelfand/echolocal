package all

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

var screenOnly = []string{
	"github.com/ygelfand/libcountertop/pkg/display/panel",
	"github.com/ygelfand/echolocal/internal/hardware/display",
	"github.com/ygelfand/echolocal/internal/hardware/gpu",
	"github.com/ygelfand/libcountertop/pkg/display/gpu",
	"github.com/ygelfand/echolocal/internal/feature/visuals",
	"github.com/ygelfand/echolocal/internal/feature/idle",
	"github.com/ygelfand/echolocal/internal/feature/apps",
	"github.com/ygelfand/libcountertop/pkg/display/apps",
	"github.com/ygelfand/echolocal/internal/ui/visual",
	"github.com/ygelfand/echolocal/internal/hardware/touch",
	"github.com/ygelfand/echolocal/internal/ui/reveal",
	"github.com/ygelfand/echolocal/internal/feature/brightness",
	"github.com/ygelfand/echolocal/internal/hardware/alsps",
	"github.com/ygelfand/echolocal/internal/feature/gui",
	"github.com/ygelfand/echolocal/internal/feature/screen",
	"github.com/ygelfand/echolocal/internal/feature/dashboard",
	"github.com/ygelfand/echolocal/internal/feature/poster",
	"github.com/ygelfand/echolocal/internal/feature/message",
	"github.com/ygelfand/echolocal/internal/feature/assistant",
	"github.com/ygelfand/echolocal/internal/feature/homecontrol",
	"github.com/ygelfand/echolocal/internal/feature/drm",
	"github.com/ygelfand/echolocal/internal/feature/weather",
	"github.com/ygelfand/libcountertop/pkg/display/videopage",
	"github.com/ygelfand/libcountertop/pkg/display/screens",
	"github.com/ygelfand/libcountertop/pkg/display/gogui",
	"github.com/go-gui-org/go-gui/gui",
}

var castAudio = []string{
	"github.com/ygelfand/echolocal/internal/feature/chromecast",
	"github.com/ygelfand/echolocal/internal/feature/playout",
	"github.com/ygelfand/libcountertop/pkg/media/cast",
	"github.com/ygelfand/libcountertop/pkg/media/playout",
}

var bluetoothAudio = []string{
	"github.com/ygelfand/echolocal/internal/feature/a2dp",
	"github.com/ygelfand/libcountertop/pkg/bluetooth",
	"github.com/ygelfand/libcountertop/pkg/bluetooth/a2dp",
}

var youtubeLounge = []string{
	"github.com/ygelfand/libcountertop/pkg/media/cast/protocols/youtube",
	"github.com/ygelfand/libcountertop/pkg/media/dial",
	"github.com/ygelfand/libcountertop/pkg/media/dialreceiver",
}

var dotCast = []string{
	"github.com/ygelfand/libcountertop/pkg/media/webm",
	"github.com/ygelfand/libcountertop/pkg/media/hls",
}

var castOnly = []string{
	"github.com/ygelfand/libcountertop/pkg/display/video",
	"github.com/ygelfand/libcountertop/pkg/display/playoutscreen",
	"github.com/ygelfand/libcountertop/pkg/media/cast/protocols/webreceiver",
	"github.com/ygelfand/libcountertop/pkg/media/cast/protocols/youtube/unplugged",
	"github.com/ygelfand/libcountertop/pkg/media/sealed",
	"github.com/ygelfand/libcountertop/pkg/media/videostream",
}

var cameraOnly = []string{
	"github.com/ygelfand/echolocal/internal/feature/livecam",
	"github.com/ygelfand/echolocal/internal/feature/rtspd",
	"github.com/ygelfand/echolocal/internal/feature/vision",
	"github.com/ygelfand/echolocal/internal/hardware/mtkcamera",
	"github.com/ygelfand/libcountertop/pkg/camera/rtspd",
	"github.com/ygelfand/libcountertop/pkg/media/rtsp",
	"github.com/ygelfand/libcountertop/pkg/camera/onvif",
}

func goList(t *testing.T, tags, pkg string, flags ...string) []string {
	t.Helper()
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go toolchain to list the build with")
	}
	args := append([]string{"list", "-e"}, flags...)
	if tags != "" {
		args = append(args, "-tags", tags)
	}
	cmd := exec.Command(gobin, append(args, pkg)...)
	cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm", "CGO_ENABLED=0")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list %s: %v", tags, err)
	}
	return strings.Fields(string(out))
}

func echodDeps(t *testing.T, tags string) []string {
	return goList(t, tags, "github.com/ygelfand/echolocal/cmd/echod", "-deps")
}

func TestOnlyHelperBoardsEmbedTheHelper(t *testing.T) {
	for tags, want := range map[string]bool{
		"noscreen,board_biscuit": false,
		"noscreen,board_donut":   false,
		"board_checkers":         false,
		"board_checkers,payload": true,
		"board_cronos,payload":   true,
		"board_crown,payload":    true,
	} {
		files := goList(
			t,
			tags,
			"github.com/ygelfand/echolocal/internal/parts",
			"-f",
			`{{join .EmbedPatterns " "}}`,
		)
		for _, part := range []string{"payload/echolocal-surface", "payload/echolocal-camera", "payload/libecholocal-camshim.so"} {
			if got := slices.Contains(files, part); got != want {
				t.Errorf("%q embeds %s %t, want %t (%v)", tags, part, got, want, files)
			}
		}
	}
}

func TestNoScreenBoardsLinkNoShowFeatures(t *testing.T) {
	for _, tag := range []string{"noscreen,board_biscuit", "noscreen,board_donut"} {
		deps := echodDeps(t, tag)
		for _, pkg := range slices.Concat(screenOnly, castOnly, cameraOnly) {
			if slices.Contains(deps, pkg) {
				t.Errorf("%q links Show feature %s", tag, pkg)
			}
		}
		for _, pkg := range deps {
			if showTree(pkg) {
				t.Errorf("%q links Show package %s", tag, pkg)
			}
		}
		for _, pkg := range slices.Concat(castAudio, dotCast, youtubeLounge, bluetoothAudio) {
			if !slices.Contains(deps, pkg) {
				t.Errorf("%q does not link %s", tag, pkg)
			}
		}
	}
}

var (
	showTrees = []string{
		"github.com/ygelfand/libcountertop/pkg/display/",
		"github.com/ygelfand/libcountertop/pkg/camera/",
		"github.com/ygelfand/libcountertop/pkg/input/touch",
	}
	noScreenDisplay = []string{
		"github.com/ygelfand/libcountertop/pkg/display/theme",
	}
)

func showTree(pkg string) bool {
	if slices.Contains(noScreenDisplay, pkg) {
		return false
	}
	return slices.ContainsFunc(showTrees, func(tree string) bool {
		return strings.HasPrefix(pkg, tree)
	})
}

func TestShowsLinkCastAndCamera(t *testing.T) {
	for _, tag := range []string{"board_checkers", "board_cronos", "board_crown"} {
		deps := echodDeps(t, tag)
		for _, pkg := range slices.Concat(castAudio, castOnly, cameraOnly, youtubeLounge, bluetoothAudio) {
			if !slices.Contains(deps, pkg) {
				t.Errorf("%s does not link %s", tag, pkg)
			}
		}
	}
}

func TestScreenBoardsLinkTheScreen(t *testing.T) {
	for _, tag := range []string{
		"board_checkers",
		"board_cronos",
		"board_crown",
		"board_rook",
	} {
		deps := echodDeps(t, tag)
		for _, pkg := range screenOnly {
			if !slices.Contains(deps, pkg) {
				t.Errorf("%s does not link %s", tag, pkg)
			}
		}
	}
}
