package main
import ("fmt";"os/exec";"time")
func main(){ c:=make(chan error,1); go func(){ c<-exec.Command("/usr/bin/true").Run() }(); select{ case e:=<-c: fmt.Println("FORK ran", e); case <-time.After(5*time.Second): fmt.Println("FORK hung") } }
