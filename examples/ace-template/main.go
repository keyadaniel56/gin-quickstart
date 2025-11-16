package main

import (
	"github.com/gin-gonic/gin"
	"github.com/yosssi/ace"
)




func setupRouter() *gin.Engine{
	router:=gin.Default()
	router.GET("/ace-example",func(ctx *gin.Context) {
		tpl,err:=ace.Load("./ace-example","",nil)
		if err!=nil{
			panic(err)
		}
		err=tpl.Execute(ctx.Writer,gin.H{
			".Name":"CDK",
			".Title":"ACE",
		})
		if err!=nil{
			panic(err)
		}
	})
	return router
}


func main(){
	r:=setupRouter()
	r.Run(":3333")
}