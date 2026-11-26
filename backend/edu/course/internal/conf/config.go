// Package biz Usecase
package conf

import (
	"encoding/json"
	"log"

	structpb "google.golang.org/protobuf/types/known/structpb"
)

// 自定义配置
type CustomConfig struct {
}

func GetExtra(extra *structpb.Struct) *CustomConfig {
	extraJSON, err := extra.MarshalJSON()
	if err != nil {
		log.Fatal("Extra.MarshalJSON", err)
	}
	customConfig := &CustomConfig{}
	err = json.Unmarshal(extraJSON, customConfig)
	if err != nil {
		log.Fatal("json.Unmarshal", err)
	}
	return customConfig
}
