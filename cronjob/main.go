package main

import (
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
)


var Session =map[string]time.Time{
	"user1":time.Now().Add(2 *time.Second),
	"user2":time.Now().Add(10* time.Second),
	"user3":time.Now().Add(15 *time.Second),
}

func ClearSession(c*cron.Cron){
	now:=time.Now()
	for user,exist:=range Session{
		if exist.Before(now){
			fmt.Println("Expires",user)
			delete(Session,user)
		}
	}
	fmt.Println("Availbale :",Session)
	if len(Session)==0{
		fmt.Println("Session is emty")
		c.Stop()
	}
}

func main(){
	c:=cron.New(cron.WithSeconds())

	c.AddFunc("@every 2s",func() {ClearSession(c)})

	c.Start()

	select{}
}