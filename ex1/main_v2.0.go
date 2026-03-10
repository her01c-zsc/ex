package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

// GameState 定义游戏世界的“绝对状态”
type GameState struct {
	PlayerX int
	PlayerY int
	Frame   int // 当前帧数
}

func main() {
	state := GameState{PlayerX: 0, PlayerY: 0, Frame: 0}

	fmt.Println("=== 游戏开始 ===")
	fmt.Println("操作说明：请输入 W(上) S(下) A(左) D(右) 并按回车发送。")
	fmt.Println("系统机制：世界每 5 秒刷新一次（Tick），期间没有输入则原地待命。")
	fmt.Println("请尝试在 5 秒内多次输入，或者干脆不输入，观察结果。按 Ctrl+C 退出。")
	fmt.Println("--------------------------------------------------")

	// 1. 创建一个带缓冲的 Channel (通道)，作为输入指令的“消息队列”
	inputChan := make(chan string, 100)

	// 2. 启动一个独立的 Goroutine（协程）专门负责无阻塞读取输入
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() { // 这里的 Scan() 是阻塞的，但因为它在独立协程中，不会卡住主循环
			text := strings.ToUpper(strings.TrimSpace(scanner.Text()))
			if text == "W" || text == "A" || text == "S" || text == "D" {
				inputChan <- text // 将合法指令放入通道
				fmt.Printf("   -> [客户端] 已发送指令: %s，等待服务器下一次 Tick 处理...\n", text)
			} else {
				fmt.Println("   -> [系统] 无效指令，请输入 W / A / S / D")
			}
		}
	}()

	// 3. 将 Tick 步长修改为 5 秒
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	// 4. 核心：Game Loop (游戏主循环)
	for {
		<-ticker.C // 严格等待 5 秒钟的“滴答”

		state.Frame++
		cmd := "NONE" // 默认状态：无输入

		// 阶段 1：非阻塞地读取这 5 秒内玩家发送的所有指令
		// 我们采用“最后一次输入生效”的策略，丢弃旧指令
	DrainLoop:
		for {
			select {
			case c := <-inputChan:
				cmd = c // 不断覆盖，保留最后一个提取到的指令
			default:
				break DrainLoop // 通道里没数据了，立刻跳出，绝不阻塞！
			}
		}

		// 阶段 2：状态更新 (Update)
		updateState(&state, cmd)

		// 阶段 3：画面渲染 (Render)
		render(state, cmd)
	}
}

// updateState 根据输入推进游戏世界
func updateState(state *GameState, cmd string) {
	switch cmd {
	case "W":
		state.PlayerY++
	case "S":
		state.PlayerY--
	case "A":
		state.PlayerX--
	case "D":
		state.PlayerX++
	// NONE 状态没有任何 case 匹配，因此坐标不变，实现了“不改变当前位置”的需求
	}
}

// render 将当前世界的逻辑状态“投影”给玩家
func render(state GameState, cmd string) {
	fmt.Printf("[服务器 Tick %03d] 最终执行: %-4s | 当前坐标 (X: %2d, Y: %2d)\n",
		state.Frame, cmd, state.PlayerX, state.PlayerY)
}