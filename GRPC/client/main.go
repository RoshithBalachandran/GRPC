package main

import (
	"context"
	"grpc-demo/proto"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)


func main(){
	conn,err:=grpc.Dial("localhost:50051",grpc.WithInsecure())
	if err!=nil{
		log.Fatalf("error while connecting with insecure %s",err)
	}
	client:=proto.NewAuthServerClient(conn)


	r:=gin.Default()

	r.POST("/signin",func(ctx *gin.Context) {
		var req proto.SigninRequest
		if err:=ctx.ShouldBindJSON(&req);err!=nil{
			ctx.JSON(http.StatusBadRequest,gin.H{"error":err.Error()})
			return
		}
		res,_:=client.Signin(context.Background(),&req)
		ctx.JSON(http.StatusOK,res)
	})
	r.Run(":8080")
}