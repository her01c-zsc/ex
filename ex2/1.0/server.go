package main

import (
	"fmt"
	"net"
)

func main() {
	// 1. Listen: 在本地的 8888 端口启动 TCP 监听
	// 这相当于服务器在操作系统中注册了一个“门牌号”
	listener, err := net.Listen("tcp", "127.0.0.1:8888")
	if err != nil {
		fmt.Println("启动服务器失败:", err)
		return
	}
	defer listener.Close()
	fmt.Println("=== 游戏服务器已启动，监听端口 8888 ===")
	fmt.Println("等待客户端连接 (Accepting connections)...")

	// 2. 主循环：不断接收新的客户端连接
	for {
		// listener.Accept() 是阻塞的，直到有真正的客户端敲门，才会往下执行
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("接收连接失败:", err)
			continue
		}

		// 打印是谁连接了我们
		fmt.Printf("[系统] 新客户端已连接: %s\n", conn.RemoteAddr().String())

		// 3. 移交处理逻辑
		handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	// defer 确保在函数结束时（无论是正常结束还是报错），连接都能被正确关闭释放
	defer conn.Close() 

	// 准备一个 1024 字节的缓冲区来接收网络数据
	buffer := make([]byte, 1024)

	// conn.Read 也是阻塞的，如果客户端连上了但不发数据，服务器就会停在这里等
	n, err := conn.Read(buffer)
	if err != nil {
		fmt.Println("读取客户端数据失败 (可能已断开):", err)
		return
	}

	// 将收到的字节流强制转换为字符串（n 表示实际收到了多少个字节）
	receivedMsg := string(buffer[:n])
	fmt.Printf("   -> [收到自客户端] %s\n", receivedMsg)

	// 4. 服务器作为“权威”，给出确认应答
	replyMsg := "服务器已仲裁您的指令：[" + receivedMsg + "]"
	_, err = conn.Write([]byte(replyMsg))
	if err != nil {
		fmt.Println("发送应答失败:", err)
	}
}