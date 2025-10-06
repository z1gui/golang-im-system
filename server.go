package main

import (
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

type Server struct {
	Ip   string
	Port int
	//在线用户的列表
	OnlineMap map[string]*User
	mapLock   sync.RWMutex
	//消息广播的channel
	Message chan string
}

// 创建一个server的接口
func NewServer(ip string, port int) *Server {
	return &Server{
		Ip:        ip,
		Port:      port,
		OnlineMap: make(map[string]*User),
		Message:   make(chan string),
	}
}

func (s *Server) Handle(conn net.Conn) {
	//...当前链接的业务
	//fmt.Println("链接建立成功")

	user := NewUser(conn, s)

	user.Online()

	//用户是否活跃的channel
	isLive := make(chan bool)

	//接收客户端发送的消息
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := conn.Read(buf)
			if n == 0 {
				user.Offline()
				return
			}
			if err != nil {
				fmt.Println("conn.Read err:", err)
				return
			}
			// 提取并规范化用户消息，去除首尾空白（包括多余换行）
			msg := strings.TrimSpace(string(buf[:n]))

			user.DoMessage(msg)
			isLive <- true
		}
	}()

	//当前阻塞
	for {
		select {
		case <-isLive:
		//当前用户是活跃的，应该重置定时器
		//不做任何处理，为了激活select，更新下面的定时器

		case <-time.After(300 * time.Second):
			//已经超时

			user.SendMsg("你被踢了！")

			//销毁资源
			close(user.C)
			conn.Close()

			return //runtime.goexit()
		}
	}

}

// 监听Message广播消息channel的goroutine，一旦有消息就发送给全部在线用户
func (s *Server) ListenMessager() {
	for {
		msg := <-s.Message
		//将msg发送给全部的在线用户
		s.mapLock.Lock()
		for _, user := range s.OnlineMap {
			user.C <- msg
		}
		s.mapLock.Unlock()
	}
}

// 广播消息的方法
func (s *Server) BroadCast(user *User, msg string) {
	sendMsg := "[" + user.Addr + "]" + user.Name + ":" + msg

	s.Message <- sendMsg
}

// 启动服务器的接口
func (s *Server) Start() {
	//socket listen
	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", s.Ip, s.Port))
	if err != nil {
		fmt.Println("net.Listen err:", err)
		return
	}
	//close listen socket
	defer listener.Close()

	//启动监听Message的goroutine
	go s.ListenMessager()

	//accpet
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("listener.Accept err:", err)
			continue
		}
		// do handle
		go s.Handle(conn)
	}

}
