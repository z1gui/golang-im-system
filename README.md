# golang-im-system
a simple golang demo about Instant Messaging System
一个简单的即时通信系统 Golang 版本

## run 
运行前确保自己的go环境已经安装好

在项目目录下执行
1. 编译服务端 go build -o main.go server server.go user.go 
2. 启动服务端 ./server
3. 编译客户端 go build -o client client.go
4. 启动客户端 ./client

## content
运行内容

- 菜单展示
- 消息广播
- 支持公聊模式
- 支持私聊模式
- 支持更改用户名
- 支持超时强踢