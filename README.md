# gin框架中间件实现jwt身份认证

## `RESTFUL API`与`API`版本控制

### 创建路由文件  
- 路由入口`router.go`文件如下：
![路由入口](images/routers.png)
- 路由`user.go`文件如下:  
![用户相关的路由](images/user.png)
- `API`输出：  
![user方法输出](images/user_func.png)

### `API`版本控制:
```golang
v1 := group.Group("/v1")
{
    v1.GET("/user/:id", user.Get)
    v1.POST("/user", user.Post)
}
v2 := group.Group("/v2")
{
    v2.GET("/user/:id", user.GetV2)
    v2.POST("/user", user.PostV2)
}
```

## `Controller`模型绑定与参数验证  

### 模型绑定  
```golang
type course struct {
	Name     string `form:"name" json:"name" binding:"required"`
	Teacher  string `form:"teacher" json:"teacher" binding:"required"`
	Duration string `form:"duration" json:"duration" binding:"required"`
}
```

### 具体实现  
```golang
func PUT(c *gin.Context) {
    req := &course{}
    err := c.BindJSON(req)
    if err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
    }
    c.JSON(http.StatusOK, req)
}
```

## 中间件与jwt实现统一鉴权  
### `cors`跨域  
- 下载命令:  
`go get github.com/gin-contrib/cors`  
- 创建一个`middleware`文件，在这个文件下创建`cors.go`文件:  
![img.png](images/cors.png)  
- 具体实现：  
```golang
api := r.Group("/api")
api.Use(middleware.Cors())
```  

### jwt身份认证  
- 下载命令  
`go get -u github.com/golang-jwt/jwt/v4`  
- 创建一个`jwt_plugin`文件，在这个文件下创建`jwt.go`文件:  
![img.png](images/jwt_plugin.png)
- 在`middleware`文件下创建`auth.go`文件:  
![img.png](images/auth.png)  
- 具体实现：
```golang
api := r.Group("/api")
api.Use(middleware.Auth())
```


## `protobuf`消息传输  

- `windows`上安装`protoc-gen-go.exe`

1. `protobuf` 官网地址：  
`https://github.com/protocolbuffers/protobuf/releases`  
2. 找到并下载`v25.1`版本的`windows`文件包  
3. 在`C:\Users\songrc`目录下创建`protobuf`的文件夹，解压上面的安装包的内容进这个文件下  
4. 配置环境变量
5. 在`course`文件下创建`course.proto`文件：
![img.png](images/course_proto.png)
6. 在命令行输出`protoc --go_out=. --go_opt=paths=source_relative .\course\course.proto`，生成文件如下:  
![img.png](images/course_pb.png)  
7. 具体实现：
```golang
out := &AddCourseResponse{
    Name:     req.Name,
    Teacher:  req.Teacher,
    Duration: req.Duration,
}
c.ProtoBuf(http.StatusOK, out)
```
