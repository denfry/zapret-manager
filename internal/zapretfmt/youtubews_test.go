package zapretfmt

import (
	"strings"
	"testing"
)

func TestParseYoutubeWSMode(t *testing.T) {
	cases := map[string]string{
		"mode=ws-disorder\r\n":           YoutubeWSDisorder,
		"MODE=WS-FAKE":                   YoutubeWSFake,
		"\ufeffmode=ws-disorder2\n":      YoutubeWSDisorder2,
		"mode=disabled":                  YoutubeWSDisabled,
		"mode=ws-fake\nmode=ws-disorder": YoutubeWSDisorder, // последняя строка, как for /f
		"mode=unknown":                   YoutubeWSDisabled,
		"x mode=ws-fake":                 YoutubeWSDisabled, // findstr /x: строка целиком
		"":                               YoutubeWSDisabled,
	}
	for in, want := range cases {
		if got := ParseYoutubeWSMode(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestYoutubeWSVars(t *testing.T) {
	if o, p := YoutubeWSVars(YoutubeWSDisabled, `C:\r\lua\`); o != "" || p != "" {
		t.Fatalf("disabled: %q %q", o, p)
	}
	o, p := YoutubeWSVars(YoutubeWSFake, `C:\r\lua\`)
	if !strings.Contains(o, `--lua-init=@"C:\r\lua\wssize-retry.lua"`) || !strings.HasSuffix(o, " --blob=gz:0x00000000") {
		t.Fatalf("options: %s", o)
	}
	if !strings.HasPrefix(p, "--name=GooglevideoWS ") || !strings.HasSuffix(p, ":ip_id=zero --new") {
		t.Fatalf("profile: %s", p)
	}
	o, _ = YoutubeWSVars(YoutubeWSDisorder, `C:\r\lua\`)
	if strings.Contains(o, "--blob=") {
		t.Fatalf("ws-disorder не должен добавлять --blob: %s", o)
	}
}
