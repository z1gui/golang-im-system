package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"os"
)

type Client struct {
	Name       string
	ServerIp   string
	ServerPort int
	conn       net.Conn
	flag       int
}

func NewClient(serverIp string, serverPort int) *Client {
	client := &Client{
		ServerIp:   serverIp,
		ServerPort: serverPort,
		flag:       999,
	}
	conn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", serverIp, serverPort))
	if err != nil {
		fmt.Println("net.Dial error:", err)
		return nil
	}
	client.conn = conn

	return client

}

// 菜单业务
func (this *Client) menu() bool {
	var flag int
	fmt.Println("1. 公聊模式")
	fmt.Println("2. 私聊模式")
	fmt.Println("3. 更改用户名")
	fmt.Println("0. 退出系统")
	fmt.Scanln(&flag)
	if flag >= 0 && flag <= 3 {
		this.flag = flag
		return true
	} else {
		fmt.Println(">>>> 输入有误，请重新输入")
		return false
	}
}

// 3、更新用户名
func (this *Client) UpdateName() bool {

	fmt.Println(">>>> 输入用户名")
	fmt.Scanln(&this.Name)
	sendMsg := "rename|" + this.Name + "\n"
	_, err := this.conn.Write([]byte(sendMsg))
	if err != nil {
		fmt.Println("conn.Write error:", err)
		return false
	}
	return true
}

// 1、公聊模式
func (this *Client) PublicChat() {
	var chatMsg string
	fmt.Println(">>>> 请输入聊天内容，exit退出")
	fmt.Scanln(&chatMsg)

	for chatMsg != "exit" {
		// 发送给服务器
		if len(chatMsg) != 0 {
			sendMsg := chatMsg + "\n"
			_, err := this.conn.Write([]byte(sendMsg))
			if err != nil {
				fmt.Println("conn.Write error:", err)
				break
			}
		}
		chatMsg = ""
		fmt.Println(">>>> 请输入聊天内容，exit退出")
		fmt.Scanln(&chatMsg)
	}
}

// 查询在线用户
func (this *Client) SelectUsers() {
	sendMsg := "who\n"
	_, err := this.conn.Write([]byte(sendMsg))
	if err != nil {
		fmt.Println("conn.Write error:", err)
		return
	}
}

// 2、私聊模式
func (this *Client) PrivateChat() {
	var toName string
	var chatMsg string

	this.SelectUsers()
	fmt.Println(">>>> 请输入聊天对象，exit退出")
	fmt.Scanln(&toName)

	for toName != "exit" {
		fmt.Println(">>>> 输入聊天内容，exit退出")
		fmt.Scanln(&chatMsg)

		for chatMsg != "exit" {
			if len(chatMsg) != 0 {
				sendMsg := "to|" + toName + "|" + chatMsg + "\n"
				_, err := this.conn.Write([]byte(sendMsg))
				if err != nil {
					fmt.Println("conn.Write error:", err)
					break
				}
			}
			chatMsg = ""
			fmt.Println(">>>> 输入聊天内容，exit退出")
			fmt.Scanln(&chatMsg)
		}

		this.SelectUsers()
		fmt.Println(">>>> 请输入聊天对象，exit退出")
		fmt.Scanln(&toName)

	}
}

func (this *Client) DealResponse() {
	// 读服务端返回的消息
	io.Copy(os.Stdout, this.conn)
}
func (this *Client) Run() {
	for this.flag != 0 {
		for !this.menu() {
		}
		switch this.flag {
		case 1:
			// 公聊模式
			this.PublicChat()
			break
		case 2:
			// 私聊模式
			this.PrivateChat()
			break
		case 3:
			this.UpdateName()
			break

		}
	}

}

var serverIp string
var serverPort int

// ./client -ip 127.0.0.1 -port 8888
func init() {
	flag.StringVar(&serverIp, "ip", "127.0.0.1", "设置服务器IP地址(默认是127.0.0.1)")
	flag.IntVar(&serverPort, "port", 8888, "设置服务器端口(默认是8888)")
}
func main() {
	flag.Parse()

	client := NewClient(serverIp, serverPort)
	if client == nil {
		fmt.Println(">>>> 连接服务器失败")
		return
	}
	fmt.Println(">>>> 连接服务器成功")

	// 启动一个监听服务器返回消息的 goroutine
	go client.DealResponse()

	// 启动客户端的业务
	client.Run()

}
