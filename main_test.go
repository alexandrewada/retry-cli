package main

import (
	"os"
	"strings"
	"testing"
)

func init() { _ = os.DevNull; _ = strings.TrimSpace }

func TestProcess(t *testing.T){ out,err:=Process("3:2"); if err!=nil||!strings.Contains(out,"ok"){t.Fatal(err,out)} }
