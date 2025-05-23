package main

import (
	"fmt"
	"pigeon/autoload"
)

func main() {
	// 載入設定檔之前，要做的事情
	autoload.Loader.SetLoadBefore(func() {
		fmt.Println("LoadBefore")
	})

	// 載入完設定檔之後，要做的事情
	autoload.Loader.SetLoadCompleted(func() {
		fmt.Println("LoadCompleted")
	})

	autoload.AutoLoader()
}
