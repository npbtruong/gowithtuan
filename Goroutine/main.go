package main

import (
	"go/goroutine/gomaxprocs"
	"go/goroutine/mutex"
)

func main() {
	//waitgroup.WaitGroup()
	//channel.Channel()
	//channel.ChannelBuffer()
	//channelwaitgroup.Channelwaitgroup()
	//channelwaitgroup.Select()
	//context.Ctx()
	//context.ContextChannel()
	mutex.Mutex()
	gomaxprocs.Gomaxprocs()
}
