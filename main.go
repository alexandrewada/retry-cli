package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"strconv"
	"time"

)

func main() {
	flag.Usage = func() { fmt.Fprintf(os.Stderr, "retry-cli — Retry simulation: attempts:successOn (prints attempts)\n") }
	flag.Parse()
	var in string
	if flag.NArg() > 0 { in = strings.Join(flag.Args(), " ") } else {
		b, err := io.ReadAll(os.Stdin)
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		in = string(b)
	}
	out, err := Process(strings.TrimSpace(in))
	if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	fmt.Println(out)
}

func Process(in string) (string, error) {
	p:=strings.Split(in,":"); attempts,success:=3,2
	if len(p)>=1{ if n,err:=strconv.Atoi(p[0]); err==nil{attempts=n} }
	if len(p)>=2{ if n,err:=strconv.Atoi(p[1]); err==nil{success=n} }
	var logs []string
	for i:=1;i<=attempts;i++{ if i==success{ logs=append(logs,fmt.Sprintf("try=%d ok",i)); return strings.Join(logs,"\n"), nil }
		logs=append(logs,fmt.Sprintf("try=%d fail",i)); time.Sleep(1*time.Millisecond) }
	return "", fmt.Errorf("exhausted\n%s", strings.Join(logs,"\n"))
}
