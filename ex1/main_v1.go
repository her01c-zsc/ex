package main

import (
	"fmt"
	"math/rand"
	"time"
)

// GameState 定义游戏世界的“绝对状态”
type GameState struct {
	PlayerX int
	PlayerY int
	Frame   int // 当前帧数
}

func main() {
	// 0. 初始化游戏状态
	state := GameState{
		PlayerX: 0,
		PlayerY: 0,
		Frame:   0,
	}

	fmt.Println("=== 游戏开始 ===")
	fmt.Println("按 Ctrl+C 退出程序")

	// 设定目标帧率 (Tick Rate)
	// 这里设为每秒 1 帧 (1 FPS)，是为了方便在控制台观察日志输出
	// 实际单机游戏中通常是 60 FPS (即 time.Second / 60)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	// 核心：Game Loop (游戏主循环)
	for {
		<-ticker.C // 阻塞等待下一个“滴答”，控制循环频率

		state.Frame++

		// 阶段 1：采集输入 (Input)
		cmd := readInput()

		// 阶段 2：状态更新 (Update)
		updateState(&state, cmd)

		// 阶段 3：画面渲染 (Render)
		render(state, cmd)
	}
}

// readInput 模拟非阻塞的输入采集
// 教学解释：真实的单机游戏会在这里读取键盘/手柄的底层硬件中断或系统 API。
// 如果使用传统的 fmt.Scanln()，程序会卡住等待用户按回车，这就破坏了“死循环”的连贯性。
func readInput() string {
	commands := []string{"UP", "DOWN", "LEFT", "RIGHT", "NONE"}
	// 随机模拟玩家本帧的输入
	return commands[rand.Intn(len(commands))]
}

// updateState 根据输入和业务规则推进游戏世界
// 教学解释：这里是游戏真正的“大脑”。一切物理碰撞、血量扣除、位移计算都在这里发生。
func updateState(state *GameState, cmd string) {
	// 根据指令修改坐标
	switch cmd {
	case "UP":
		state.PlayerY++
	case "DOWN":
		state.PlayerY--
	case "LEFT":
		state.PlayerX--
	case "RIGHT":
		state.PlayerX++
	}
	
	// 这里还可以包含与输入无关的状态更新，例如：
	// - 怪物自动巡逻移动
	// - 毒圈自动缩小
	// - 玩家Buff持续时间减少
}

// render 将当前世界的逻辑状态“投影”给玩家
// 教学解释：在控制台用 Print 替代了调用显卡 API (OpenGL/DirectX) 画像素。
func render(state GameState, cmd string) {
	fmt.Printf("[第 %03d 帧] 玩家输入: %-5s | 世界状态: 玩家坐标 (X: %2d, Y: %2d)\n",
		state.Frame, cmd, state.PlayerX, state.PlayerY)
}