package main

import (
	"fmt"
	"net"
)

func main() {
	fmt.Println("=== 游戏客户端启动 ===")

	// 1. Dial: 拨号建连。主动连接服务器的 IP 和端口
	// 在底层，这行代码触发了 TCP 的三次握手
	conn, err := net.Dial("tcp", "127.0.0.1:8888")
	if err != nil {
		fmt.Println("连接服务器失败，请确认服务器已启动:", err)
		return
	}
	defer conn.Close() // 无论如何，退出程序时关闭连接
	fmt.Println("[系统] 成功连接到服务器!")

	// 2. 准备发送数据 (模拟玩家本帧按下的操作，结合了实验一的概念)
	sendMsg := "Action: Move_Forward"
	fmt.Printf("[客户端发送] 玩家意图: %s\n", sendMsg)

	// 3. Write: 将字符串转为底层字节流 ([]byte) 发送给服务器
	_, err = conn.Write([]byte(sendMsg))
	if err != nil {
		fmt.Println("发送数据失败:", err)
		return
	}

	// 4. Read: 等待并读取服务器的应答
	buffer := make([]byte, 1024)
	n, err := conn.Read(buffer) // 阻塞等待服务器回包
	if err != nil {
		fmt.Println("读取服务器应答失败:", err)
		return
	}

	fmt.Printf("[收到自服务器] %s\n", string(buffer[:n]))
}