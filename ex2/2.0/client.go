

package main

import (
	"fmt"
	"net"
	"time"
)

func main() {
	fmt.Println("=======================================")
	fmt.Println("            游戏客户端启动             ")
	fmt.Println("=======================================")

	fmt.Println("\n[阶段 1: 建立连接] 正在向服务器 (127.0.0.1:8888) 发起 TCP 拨号...")
	time.Sleep(1 * time.Second) // 模拟客户端初始化过程
	
	conn, err := net.Dial("tcp", "127.0.0.1:8888")
	if err != nil {
		fmt.Println("连接服务器失败，请确认服务器已启动:", err)
		return
	}
	defer conn.Close()
	fmt.Println("=> 拨号成功！TCP 三次握手完成。")

	fmt.Println("\n[阶段 2: 发送数据] 玩家按下了 '向前移动' 键。")
	fmt.Println("=> 准备将意图序列化为字节流并发送...")
	time.Sleep(5 * time.Second) // 给学生留出观察时间
	
	sendMsg := "Action: Move_Forward"
	_, err = conn.Write([]byte(sendMsg))
	if err != nil {
		return
	}
	fmt.Println("=> 数据已发送至网络！")

	fmt.Println("\n[阶段 3 & 4: 等待响应] 客户端进入阻塞状态，死等服务器的回包...")
	// 注意：在这一步，客户端会卡住，配合服务端的 3 秒“逻辑仲裁”睡眠时间，
	// 学生能直观感受到什么是“同步阻塞等待（Blocking）”
	
	buffer := make([]byte, 1024)
	n, err := conn.Read(buffer) 
	if err != nil {
		return
	}

	fmt.Printf("\n=> 叮！收到服务器的权威回执: [%s]\n", string(buffer[:n]))
	fmt.Println("\n[客户端退出] 渲染画面，连接断开。")
}