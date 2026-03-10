package main

import (
	"fmt"
	"net"
	"time"
)

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:8888")
	if err != nil {
		fmt.Println("启动服务器失败:", err)
		return
	}
	defer listener.Close()

	fmt.Println("=======================================")
	fmt.Println("   游戏权威服务器已启动 (端口: 8888)   ")
	fmt.Println("=======================================")

	for {
		fmt.Println("\n[阶段 1: 建立连接] 监听中，等待客户端敲门...")
		conn, err := listener.Accept()
		if err != nil {
			continue
		}

		fmt.Printf("=> 成功！新客户端已接入 (IP: %s)\n", conn.RemoteAddr().String())
		// 刻意停顿，让观察者看清连接已建立，但还没发数据
		time.Sleep(5 * time.Second)

		handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	buffer := make([]byte, 1024)

	fmt.Println("\n[阶段 2: 接收数据] 阻塞读取中，等待客户端发来指令...")
	n, err := conn.Read(buffer) // 程序会停在这里，直到客户端 Write
	if err != nil {
		return
	}

	receivedMsg := string(buffer[:n])
	// 模拟网络传输耗时
	time.Sleep(5 * time.Second)
	fmt.Printf("=> 收到来自客户端的字节流并解析: [%s]\n", receivedMsg)

	fmt.Println("\n[阶段 3: 逻辑仲裁] 服务器正在校验该操作的合法性...")
	// 模拟复杂的服务器游戏逻辑计算（例如：查血量、算碰撞）
	time.Sleep(5 * time.Second)
	fmt.Println("=> 仲裁完毕：操作合法，允许移动。")

	fmt.Println("\n[阶段 4: 下发回执] 正在将服务器最新状态推回给客户端...")
	replyMsg := "Server_ACK: 允许移动，你当前的新坐标是 (10, 20)"
	// 模拟网络延迟
	time.Sleep(5 * time.Second)
	_, err = conn.Write([]byte(replyMsg))
	if err == nil {
		fmt.Println("=> 回执下发成功！本次会话结束。")
		fmt.Println("---------------------------------------")
	}
}
