package main

import (
	"encoding/json"
	"fmt"
	"net"
	"time"
)

type GameMessage struct {
	Action    string  `json:"action"`
	PlayerID  int     `json:"player_id"`
	PositionX float64 `json:"pos_x"`
	PositionY float64 `json:"pos_y"`
}

func main() {
	fmt.Println("==================================================")
	fmt.Println("=== 实验 3.1：TCP 粘包灾难现场演示 (反面教材) ===")
	fmt.Println("==================================================")

	listener, err := net.Listen("tcp", "127.0.0.1:8888")
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	go runServer(listener)
	time.Sleep(500 * time.Millisecond)
	runClient()
	time.Sleep(1 * time.Second)
}

// 灾难版发送：没有任何边界保护，直接序列化后死命往网卡里塞
func sendRawJSON(conn net.Conn, msg interface{}) {
	payload, _ := json.Marshal(msg)
	conn.Write(payload) // 【致命错误】去掉了 4 字节的长度前缀！
}

// 灾难版接收：不知道数据有多长，只能用一个大数组瞎接
func runServer(listener net.Listener) {
	conn, err := listener.Accept()
	if err != nil {
		return
	}
	defer conn.Close()
	fmt.Println("[服务端] 客户端已连接，开始瞎子摸象式读取...")

	buffer := make([]byte, 1024) // 准备一个 1024 字节的大桶接水

	// 模拟服务器稍微卡顿了一下（或者处理比较慢），导致网卡缓冲区积压了数据
	time.Sleep(100 * time.Millisecond)

	n, err := conn.Read(buffer) // 【致命错误】一次性把管子里的水全抽出来
	if err != nil {
		return
	}

	rawString := string(buffer[:n])
	fmt.Println("\n>>> 【服务端惊恐地发现】它一次性读到了以下原始字节流：")
	fmt.Println(rawString)
	fmt.Println("<<<")

	var msg GameMessage
	fmt.Println("\n[服务端] 试图将这坨粘在一起的数据交给 JSON 解析器...")
	
	// 试图反序列化
	err = json.Unmarshal(buffer[:n], &msg)
	if err != nil {
		fmt.Printf("❌ [服务端彻底崩溃] JSON 解析致命错误: %v\n", err)
		fmt.Println("   原因分析：JSON 解析器遇到了两个紧挨着的 {}，它不知道该怎么处理！")
	} else {
		fmt.Println("✅ 居然解析成功了？(这在粘包情况下是不可能的)")
	}
}

func runClient() {
	conn, err := net.Dial("tcp", "127.0.0.1:8888")
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	messages := []GameMessage{
		{Action: "Move", PlayerID: 1001, PositionX: 10.5, PositionY: 20.0},
		{Action: "Attack", PlayerID: 1001, PositionX: 10.5, PositionY: 20.0},
		{Action: "Move", PlayerID: 1001, PositionX: 12.0, PositionY: 22.5},
	}

	fmt.Println("[客户端] 准备在一瞬间连续发送 3 条结构化指令 (不加长度头)...")
	for i, msg := range messages {
		sendRawJSON(conn, msg)
		fmt.Printf("   -> 第 %d 条指令已强制推入底层 TCP 协议栈\n", i+1)
	}
}