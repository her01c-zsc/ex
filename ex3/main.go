package main

import (	
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"time"
)

// GameMessage 定义了我们要在网络中传输的结构化数据（代替之前的纯字符串）
type GameMessage struct {
	Action    string  `json:"action"`     // 例如："Move", "Attack"
	PlayerID  int     `json:"player_id"`  // 玩家编号
	PositionX float64 `json:"pos_x"`      // X坐标
	PositionY float64 `json:"pos_y"`      // Y坐标
}

func main() {
	fmt.Println("=== 实验三：TCP 粘包处理与 JSON 序列化演示 ===")

	// 1. 启动本地测试服务器
	listener, err := net.Listen("tcp", "127.0.0.1:8888")
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	// 启动一个独立的协程运行 Server
	go runServer(listener)

	// 给服务器一点时间启动
	time.Sleep(500 * time.Millisecond)

	// 2. 启动客户端进行测试
	runClient()
	
	// 等待日志打印完毕
	time.Sleep(1 * time.Second)
}

// =====================================================================
// 核心函数 1：封包并发送 (sendJSON)
// 演示目标：将结构体转为 JSON，并在头部加上 4 字节的长度信息
// =====================================================================
func sendJSON(conn net.Conn, msg interface{}) error {
	// 1. JSON 序列化：将 Go 结构体变成 []byte 字节流
	payload, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	// 2. 计算 payload 的长度 (转换为 uint32，正好占 4 个字节)
	length := uint32(len(payload))

	// 3. 写入 4 字节的长度头 (使用大端序 BigEndian，这是网络传输的标准规范)
	err = binary.Write(conn, binary.BigEndian, length)
	if err != nil {
		return err
	}

	// 4. 写入真正的 JSON 负载数据
	_, err = conn.Write(payload)
	return err
}

// =====================================================================
// 核心函数 2：接收并拆包 (recvJSON)
// 演示目标：先读 4 字节知道有多长，再精确读取对应长度的数据，最后反序列化
// =====================================================================
func recvJSON(conn net.Conn, msg interface{}) error {
	// 1. 先准备一个 4 字节的变量，用来接收包头
	var length uint32

	// 2. 精确读取 4 个字节 (解析为大端序的 uint32)
	err := binary.Read(conn, binary.BigEndian, &length)
	if err != nil {
		return err
	}

	// 3. 根据刚刚读到的长度，创建一个精确大小的缓冲区
	payload := make([]byte, length)

	// 4. 【极度重要】使用 io.ReadFull 而不是 conn.Read
	// conn.Read 可能会在数据没到达时提前返回（半包），
	// io.ReadFull 会死死阻塞，直到把 payload 数组填满为止！
	_, err = io.ReadFull(conn, payload)
	if err != nil {
		return err
	}

	// 5. JSON 反序列化：将完整的 []byte 还原为 Go 结构体
	return json.Unmarshal(payload, msg)
}

// =====================================================================
// 模拟服务端逻辑
// =====================================================================
func runServer(listener net.Listener) {
	conn, err := listener.Accept()
	if err != nil {
		return
	}
	defer conn.Close()
	fmt.Println("[服务端] 成功接收客户端连接，开始监听数据流...")

	for {
		var msg GameMessage
		// 调用核心的拆包函数
		err := recvJSON(conn, &msg)
		if err != nil {
			if err == io.EOF {
				fmt.Println("[服务端] 客户端已断开连接")
			} else {
				fmt.Println("[服务端] 解析数据出错:", err)
			}
			return
		}
		
		fmt.Printf("[服务端-成功解包] 收到玩家 %d 的指令: %s, 坐标(%.1f, %.1f)\n", 
			msg.PlayerID, msg.Action, msg.PositionX, msg.PositionY)
	}
}

// =====================================================================
// 模拟客户端逻辑
// =====================================================================
func runClient() {
	conn, err := net.Dial("tcp", "127.0.0.1:8888")
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	fmt.Println("[客户端] 成功连接服务器，准备【瞬间连续】发送 3 条消息以触发粘包环境...")

	// 模拟玩家在极短时间内连续发出了 3 个动作
	messages := []GameMessage{
		{Action: "Move", PlayerID: 1001, PositionX: 10.5, PositionY: 20.0},
		{Action: "Attack", PlayerID: 1001, PositionX: 10.5, PositionY: 20.0},
		{Action: "Move", PlayerID: 1001, PositionX: 12.0, PositionY: 22.5},
	}

	// 使用一个 for 循环，不加任何 Sleep 停顿，疯狂写入网卡
	for i, msg := range messages {
		err := sendJSON(conn, msg)
		if err != nil {
			fmt.Println("[客户端] 发送失败:", err)
			return
		}
		fmt.Printf("[客户端] 第 %d 条消息流已推入网卡缓冲区\n", i+1)
	}
}