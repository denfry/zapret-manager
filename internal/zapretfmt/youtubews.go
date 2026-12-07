package zapretfmt

import (
	"regexp"
	"strings"

	"zapret-manager/internal/textutil"
)

// YouTube WS — режим обхода для googlevideo.com в zapret2 (релизы 2.0.0+). service.bat
// читает его из utils\youtube_ws.enabled (строка mode=<имя>) и подставляет в стратегии
// переменные %YoutubeWSOptions% (глобальные ключи winws2) и %YoutubeWSProfile% (отдельный
// профиль перед остальными). Здесь — то же самое, что делают :youtube_ws_status и
// :youtube_ws_mode в service.bat 2.0.0.

// Режимы YouTube WS.
const (
	YoutubeWSDisabled    = "disabled"
	YoutubeWSFake        = "ws-fake"
	YoutubeWSDisorder    = "ws-disorder"
	YoutubeWSDisorder2   = "ws-disorder2"
	DefaultYoutubeWSMode = YoutubeWSDisorder // так service.bat, если файла нет
)

// youtubeWSModes: действия над ClientHello и необязательный глобальный ключ, как в service.bat.
var youtubeWSModes = map[string]struct{ actions, extra string }{
	YoutubeWSFake: {
		"--lua-desync=fake:blob=gz:tcp_seq=-10000:tcp_ack=-66000:ip_id=zero:repeats=5 --lua-desync=multidisorder:pos=1,midsld:ip_id=zero",
		"--blob=gz:0x00000000",
	},
	YoutubeWSDisorder:  {"--lua-desync=multidisorder:pos=1,midsld-1:ip_id=zero", ""},
	YoutubeWSDisorder2: {"--lua-desync=multidisorder:pos=1,sld+2,midsld+2,endhost-3:ip_id=zero", ""},
}

// findstr /i /r /x /c:"mode=[a-z][a-z0-9-]*"
var youtubeWSLineRe = regexp.MustCompile(`(?i)^mode=[a-z][a-z0-9-]*$`)

// ParseYoutubeWSMode — режим из содержимого utils\youtube_ws.enabled. Если строк mode=
// несколько, берётся последняя (как for /f в service.bat). Нет строки или режим
// неизвестен — disabled.
func ParseYoutubeWSMode(content string) string {
	requested := ""
	for ln := range strings.SplitSeq(string(textutil.StripBOM([]byte(content))), "\n") {
		ln = strings.TrimRight(ln, "\r")
		if youtubeWSLineRe.MatchString(ln) {
			requested = strings.ToLower(ln[len("mode="):])
		}
	}
	if _, ok := youtubeWSModes[requested]; ok {
		return requested
	}
	return YoutubeWSDisabled
}

// YoutubeWSVars — значения %YoutubeWSOptions% и %YoutubeWSProfile% для режима. luaDir —
// абсолютный путь к папке lua релиза с завершающим «\»: service.bat пишет ..\lua\ и
// полагается на рабочую папку bin, а у службы и тестового запуска её может не быть.
func YoutubeWSVars(mode, luaDir string) (options, profile string) {
	m, ok := youtubeWSModes[mode]
	if !ok {
		return "", ""
	}
	options = `--wf-tcp-empty=1 --ipcache-hostname=1 --lua-init=@"` + luaDir + `wssize-compensate.lua" --lua-init=@"` + luaDir + `wssize-retry.lua"`
	if m.extra != "" {
		options += " " + m.extra
	}
	profile = "--name=GooglevideoWS --filter-tcp=443 --hostlist-domains=googlevideo.com --payload=all --in-range=-s1 --lua-desync=wssize_first_retry --lua-desync=wssize_compensate --in-range=x --lua-desync=wssize:wsize=1:scale=1 --payload=tls_client_hello " +
		m.actions + " --new"
	return options, profile
}
