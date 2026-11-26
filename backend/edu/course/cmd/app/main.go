// Package main main
package main

import (
	"flag"
	"os"

	"github.com/zhixingdx/oipivot/backend/pkg/app"
	"github.com/zhixingdx/oipivot/backend/pkg/logger"
	"github.com/zhixingdx/oipivot/backend/pkg/trace"

	_ "go.uber.org/automaxprocs"
)

// go build -ldflags "-X main.Version=x.y.z"
var (
	// Name is the name of the compiled software.
	Name = "eduCourse"
	// Version is the version of the compiled software.
	Version string
	// flagconf is the config flag.
	flagconf string

	id, _ = os.Hostname()
)

func init() {
	flag.StringVar(&flagconf, "conf", "../../configs", "config path, eg: -conf config.yaml")
}

func main() {
	flag.Parse()
	c, conf := app.LoadFileConf(flagconf)
	defer c.Close()

	conf = app.UpdateDefaultConfig(conf, id, Name, Version)

	logger := logger.GetLogger(conf)

	if conf.Trace != nil {
		tErr := trace.SetTracerProvider(conf.Trace)
		if tErr != nil {
			panic(tErr)
		}
	}

	appInstance, cleanup, err := wireApp(conf, logger)
	if err != nil {
		panic(err)
	}
	defer cleanup()

	// start and wait for stop signal
	if err := appInstance.Run(); err != nil {
		panic(err)
	}
}
