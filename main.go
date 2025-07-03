package main

import (
	"fmt"
	"num/tests"
	"os"
	"time"

	"github.com/kopytkg/golog"
)

func main() {
	/*
	   LOGGING
	*/
	golog.LOGLEVEL = golog.DEBUG
	golog.CLILOG = golog.ENABLED

	timestamp := time.Now().Unix()
	tmp := os.TempDir()
	err := golog.EnableLogFile(fmt.Sprintf("%s/num-%d", tmp, timestamp))
	if err != nil {
		panic(err)
	}

	/* 	tests.Main_16_02_2024() */
	tests.Main_18_02_2024()
}
