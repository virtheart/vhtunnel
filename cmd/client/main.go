package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"
	"time"

	"vhtunnel/client"
	"vhtunnel/client/icon"
	"vhtunnel/client/web"

	"github.com/getlantern/systray"
	"github.com/spf13/cobra"
)

var (
	port     int
	console  string
	headless bool
)

// 配置文件路径
var (
	homeDir, _ = os.UserHomeDir()
	// 默认工作目录改为 exe 同级目录
	workDir = func() string {
		if exe, err := os.Executable(); err == nil {
			return filepath.Dir(exe)
		}
		return "."
	}()
	pidFile = filepath.Join(workDir, "vhtunnel.pid")
	logFile = filepath.Join(workDir, "vhtunnel.log")
)

func logDebug(msg string) {
	// 写入 exe 同级目录下的 debug.log
	f, err := os.OpenFile(filepath.Join(workDir, "debug.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err == nil {
		defer f.Close()
		f.WriteString(time.Now().Format(time.RFC3339) + " " + msg + "\n")
	}
}

func init() {
	// 确保工作目录存在
	if err := os.MkdirAll(workDir, 0755); err != nil {
		log.Printf("Failed to create work dir: %v", err)
	}
}

func main() {
	// 防止 Windows GUI 模式下因为 Stdout/Stderr 阻塞
	if runtime.GOOS == "windows" {
		f, _ := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
		if f != nil {
			os.Stdout = f
			os.Stderr = f
		}
	}

	defer func() {
		if r := recover(); r != nil {
			logDebug(fmt.Sprintf("Panic: %v\nStack: %s", r, debug.Stack()))
			// 在 Windows GUI 模式下，panic 不会显示在控制台，所以必须写入文件
			os.Exit(1)
		}
	}()

	logDebug("VHTunnel Client starting...")
	logDebug(fmt.Sprintf("WorkDir: %s", workDir))

	// 硬编码配置，不再加载 client.yaml
	logDebug("Initializing with hardcoded config...")
	client.GlobalConfig.Web.Port = 5431
	client.GlobalConfig.Console.Addr = "https://vhtunnel.api.virtheart.com"
	client.GlobalConfig.Proxies = make(map[string]client.ProxyConfig)

	// 默认值
	defaultPort := 5431
	defaultConsole := "https://vhtunnel.api.virtheart.com"

	// 根命令 (运行主程序)
	var rootCmd = &cobra.Command{
		Use:   "vhtunnel",
		Short: "VHTunnel Client",
		Run: func(cmd *cobra.Command, args []string) {
			logDebug("rootCmd Run called")
			runApp(port, console, headless)
		},
	}
	// 禁用 Mousetrap，防止双击启动时 cobra 阻塞或退出
	cobra.MousetrapHelpText = ""

	rootCmd.PersistentFlags().IntVar(&port, "port", defaultPort, "Web UI port")
	rootCmd.PersistentFlags().StringVar(&console, "console", defaultConsole, "Console URL")
	rootCmd.PersistentFlags().BoolVar(&headless, "headless", false, "Run in headless mode (no system tray)")

	// Start 命令
	var startCmd = &cobra.Command{
		Use:   "start",
		Short: "Start VHTunnel client in background",
		Run: func(cmd *cobra.Command, args []string) {
			logDebug("Executing start command")
			startDaemon()
		},
	}

	// Stop 命令
	var stopCmd = &cobra.Command{
		Use:   "stop",
		Short: "Stop VHTunnel client",
		Run: func(cmd *cobra.Command, args []string) {
			logDebug("Executing stop command")
			stopDaemon()
		},
	}

	// Restart 命令
	var restartCmd = &cobra.Command{
		Use:   "restart",
		Short: "Restart VHTunnel client",
		Run: func(cmd *cobra.Command, args []string) {
			stopDaemon()
			time.Sleep(1 * time.Second)
			startDaemon()
		},
	}

	// Log 命令
	var logCmd = &cobra.Command{
		Use:   "log",
		Short: "Show last 300 lines of log",
		Run: func(cmd *cobra.Command, args []string) {
			showLogs()
		},
	}

	rootCmd.AddCommand(startCmd, stopCmd, restartCmd, logCmd)

	logDebug("Executing rootCmd...")
	if err := rootCmd.Execute(); err != nil {
		logDebug(fmt.Sprintf("rootCmd execute error: %v", err))
		fmt.Println(err)
		os.Exit(1)
	}
	logDebug("rootCmd execute finished")
}

// 实际运行应用程序逻辑
func runApp(port int, console string, headless bool) {
	logDebug("runApp called")
	// 设置日志输出到文件和控制台
	setupLogging()

	// 写入 PID 文件
	if err := writePID(); err != nil {
		log.Printf("Warning: Failed to write PID file: %v", err)
	}
	defer os.Remove(pidFile)

	log.Printf("Starting VHTunnel Client Web UI on port %d...", port)
	log.Printf("Console URL: %s", console)

	// 如果是 Headless 模式，直接运行 Web 服务并阻塞
	if headless {
		log.Println("Running in headless mode...")
		if err := web.StartServer(port, console); err != nil {
			log.Fatalf("Server error: %v", err)
		}
		return
	}

	// 否则运行系统托盘模式
	// 在 goroutine 中启动 Web 服务
	go func() {
		if err := web.StartServer(port, console); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// 启动系统托盘（必须在主线程运行）
	systray.Run(func() {
		onReady(port)
	}, onExit)
}

func setupLogging() {
	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("Failed to open log file: %v", err)
		return
	}
	// 同时输出到文件和 stdout (如果是前台运行，stdout 有用；如果是后台，stdout 会被丢弃或重定向)
	// 这里我们只设置 log 包的输出，对于 daemon 启动的进程，通常没有 stdout
	log.SetOutput(f)
}

func writePID() error {
	pid := os.Getpid()
	return os.WriteFile(pidFile, []byte(strconv.Itoa(pid)), 0644)
}

func startDaemon() {
	// 检查是否已运行
	if _, err := os.Stat(pidFile); err == nil {
		fmt.Println("VHTunnel appears to be running (PID file exists).")
		return
	}

	// 获取当前执行文件路径
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}

	// 构建参数：保留 port 和 console 设置，强制开启 headless 模式
	// 注意：后台服务默认使用 headless 模式，避免托盘依赖问题
	args := []string{"--headless", "--port", strconv.Itoa(port), "--console", console}

	cmd := exec.Command(exe, args...)

	// 设置日志文件用于捕获标准输出/错误（作为守护进程的额外保障）
	logF, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf("Failed to open log file: %v\n", err)
		return
	}
	cmd.Stdout = logF
	cmd.Stderr = logF

	// 启动进程
	if err := cmd.Start(); err != nil {
		fmt.Printf("Failed to start vhtunnel: %v\n", err)
		return
	}

	fmt.Printf("VHTunnel started in background (PID: %d)\n", cmd.Process.Pid)
	fmt.Printf("Logs: %s\n", logFile)
}

func stopDaemon() {
	data, err := os.ReadFile(pidFile)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("VHTunnel is not running (PID file not found).")
			return
		}
		log.Fatal(err)
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		log.Fatal("Invalid PID file content")
	}

	process, err := os.FindProcess(pid)
	if err != nil {
		fmt.Printf("Failed to find process: %v\n", err)
		return
	}

	// 发送信号
	if runtime.GOOS == "windows" {
		err = process.Kill()
	} else {
		err = process.Signal(syscall.SIGTERM)
	}

	if err != nil {
		fmt.Printf("Failed to stop process: %v\n", err)
		return
	}

	fmt.Println("VHTunnel stopped.")
	os.Remove(pidFile)
}

func showLogs() {
	file, err := os.Open(logFile)
	if err != nil {
		fmt.Printf("Failed to open log file: %v\n", err)
		return
	}
	defer file.Close()

	// 简单实现：读取所有行，取最后 300 行
	// 对于大文件可能效率不高，但够用
	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
		if len(lines) > 300 {
			lines = lines[1:]
		}
	}

	for _, line := range lines {
		fmt.Println(line)
	}
}

// --- Systray Callbacks ---

func onReady(port int) {
	logDebug("Systray onReady called")
	icon := getIcon()
	logDebug(fmt.Sprintf("Icon data size: %d bytes", len(icon)))
	if len(icon) == 0 {
		logDebug("WARNING: Icon data is empty!")
	}
	systray.SetIcon(icon)
	systray.SetTitle("VHTunnel")
	systray.SetTooltip("VHTunnel Client")

	// 启动时自动打开浏览器
	targetURL := fmt.Sprintf("http://127.0.0.1:%d", port)
	logDebug(fmt.Sprintf("Opening browser: %s", targetURL))
	openBrowser(targetURL)

	mOpen := systray.AddMenuItem("打开管理面板", "Open Management Panel")
	mQuit := systray.AddMenuItem("退出", "Quit VHTunnel")

	go func() {
		for {
			select {
			case <-mOpen.ClickedCh:
				openBrowser(fmt.Sprintf("http://127.0.0.1:%d", port))
			case <-mQuit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

func onExit() {
	log.Println("VHTunnel Client exiting...")
	os.Remove(pidFile)
}

func openBrowser(url string) {
	var err error
	switch runtime.GOOS {
	case "linux":
		err = exec.Command("xdg-open", url).Start()
	case "windows":
		err = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		err = exec.Command("open", url).Start()
	default:
		err = fmt.Errorf("unsupported platform")
	}
	if err != nil {
		log.Printf("Failed to open browser: %v", err)
	}
}

func getIcon() []byte {
	return icon.GetIcon()
}
