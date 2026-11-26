// Package lang config
package lang

/* cSpell:disable */

import (
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/zhixingdx/oipivot/backend/pkg/lang"
	"golang.org/x/text/language"
)

const (
// testKey lang.MsgKey = "test"
)

// MsgMap message key
var dfMsgMap = map[lang.MsgKey]*i18n.Message{
	// testKey: {
	// 	ID:    testKey.String(),
	// 	Other: "test",
	// },
}

var zhMsgMap = map[lang.MsgKey]*i18n.Message{
	// testKey: {
	// 	ID:    testKey.String(),
	// Other: "测试",
	// },
}

var zhHKMsgMap = map[lang.MsgKey]*i18n.Message{
	// testKey: {
	// 	ID:    testKey.String(),
	// Other: "測試",
	// },
}

var ruMsgMap = map[lang.MsgKey]*i18n.Message{
	// testKey: {
	// 	ID:    testKey.String(),
	// 	Other: "тест",
	// },
}

var langMap = map[language.Tag]map[lang.MsgKey]*i18n.Message{
	language.English:            dfMsgMap,
	language.Chinese:            zhMsgMap,
	language.TraditionalChinese: zhHKMsgMap,
	language.Russian:            ruMsgMap,
}
