package main

import (
	"context"
	"fmt"
	"grpc/proto"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)


func main(){
	conn,err:=grpc.Dial("localhost:50051",grpc.WithInsecure())
	if err!=nil{
		log.Fatal(err)
	}
	client:=proto.NewAuthServerClient(conn)

	r:=gin.Default()
	r.POST("/signin",func(ctx *gin.Context) {
		var req proto.SignupRequest
		if err:=ctx.ShouldBindJSON(&req);err!=nil{
			ctx.JSON(http.StatusBadRequest,gin.H{"error":"invadli credential"})
			return
		}
		res,_:=client.Signup(context.Background(),&req)
		ctx.JSON(http.StatusOK,res)
	})
	r.POST("/login",func(ctx *gin.Context) {
		var req proto.LoginRequest
		if err:=ctx.ShouldBindJSON(&req);err!=nil{
			ctx.JSON(http.StatusBadRequest,gin.H{"error":"invalid credential for login"})
			return
		}
		res,_:=client.Login(context.Background(),&req)
		ctx.JSON(http.StatusOK,res)
	})

	fmt.Println("Rest api running on port 8050")
	r.Run(":8050")
	
}