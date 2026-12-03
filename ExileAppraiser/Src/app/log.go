package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func logf(f string, a ...any) {
	logMu.Lock()
	defer logMu.Unlock()
	fp, err := os.OpenFile(filepath.Join(exeDir, "overlay-log.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer fp.Close()
	if st, _ := fp.Stat(); st != nil && st.Size() > 2<<20 {
		fp.Truncate(0)
	}
	fmt.Fprintf(fp, time.Now().Format("01-02 15:04:05 ")+f+"\r\n", a...)
}
