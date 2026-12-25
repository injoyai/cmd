package resource

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/injoyai/cmd/config"
	"github.com/injoyai/cmd/tool"
	"github.com/injoyai/goutil/notice"
	"github.com/injoyai/goutil/oss"
)

// downloader 是一种下载方式。Match 只判断是否适用，不修改配置或执行下载。
// Dependencies 校验参数、确定输出名称并返回依赖的资源名，不执行安装。
// Download 返回文件或目录路径；exist 仅在跳过已存在的目标文件时为 true。
// 失败时返回错误，由调用方决定重试，完成通知由包级 Download 统一处理。
type downloader interface {
	Match(resource string) bool
	Dependencies(op *Task) ([]string, error)
	Download(ctx context.Context, op *Task) (filename string, exist bool, err error)
}

// 匹配优先级由列表顺序决定，HTTP 和仓库资源下载作为最后的兜底。
var downloaders = []downloader{
	templateDownloader{Templates: Templates},
	builtinDownloader{},
	telegramDownloader{},
	streamDownloader{},
	nm3u8Downloader{},
	galleryDownloader{},
	aria2Downloader{},
	ytdlpDownloader{},
	httpDownloader{},
}

// MustDownload 只重试临时网络故障，其他错误直接返回，由调用方停止后续操作。
// CLI 允许无限重试，等待间隔最多 30 秒；用户可通过信号或 context 取消。
func MustDownload(ctx context.Context, op *Config) (string, bool, error) {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	//忽略正则的资源地址
	ignore := config.GetString("proxy.ignore")
	if op != nil && len(ignore) > 0 {
		op.ProxyIgnore = strings.Split(ignore, ",")
	}

	wait := time.Second * 2
	for {
		filename, exist, err := Download(ctx, op)
		if err == nil || !IsRetryable(err) {
			return filename, exist, err
		}
		wait = min(wait+2*time.Second, 30*time.Second)
		op.Errorf("下载失败, %s 后重试: %v\n", wait, err)
		if err := WaitDownload(ctx, wait); err != nil {
			return "", false, err
		}
	}
}

// Download 选择第一个匹配的下载器，失败时返回错误，不切换下载方式。
func Download(ctx context.Context, op *Config) (filename string, exist bool, err error) {
	if err := ctx.Err(); err != nil {
		return "", false, err
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	if op == nil || len(op.Resource) == 0 {
		return "", false, errors.New("请输入需要下载的资源")
	}
	task, err := NewTask(op)
	if err != nil {
		return "", false, err
	}
	task.Ctx = ctx
	defer task.Close()
	filename, exist, err = download(ctx, task, make(map[*Info]bool))
	if err != nil {
		return "", false, err
	}
	if !exist && task.NoticeEnable {
		tool.PublishNotice(&notice.Message{Title: "下载完成", Content: task.NoticeText})
	}
	return filename, exist, nil
}

// download 共用业务下载和依赖安装流程，重试与通知由外层入口负责。
func download(ctx context.Context, task *Task, visiting map[*Info]bool) (string, bool, error) {
	if err := ctx.Err(); err != nil {
		return "", false, err
	}
	task.Ctx = ctx
	if info := Resources[task.Resource]; info != nil {
		if visiting[info] {
			return "", false, fmt.Errorf("资源循环依赖: %s", task.Resource)
		}
		visiting[info] = true
		defer delete(visiting, info)
	}
	d, err := selectDownloader(task)
	if err != nil {
		return "", false, err
	}
	dependencies, err := d.Dependencies(task)
	if err != nil {
		return "", false, err
	}
	if err := resolveDependencies(ctx, task, dependencies, visiting); err != nil {
		return "", false, err
	}
	return d.Download(ctx, task)
}

func resolveDependencies(ctx context.Context, task *Task, names []string, visiting map[*Info]bool) error {
	if task.tools == nil {
		task.tools = make(map[string]string)
	}
	if visiting == nil {
		visiting = make(map[*Info]bool)
	}
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return err
		}
		info := Resources[name]
		if info == nil {
			return fmt.Errorf("依赖资源不存在: %s", name)
		}
		filename := task.tools[info.Local]
		if filename == "" {
			var err error
			filename, err = exec.LookPath(info.Local)
			if err != nil {
				child, err := NewTask(&Config{
					Resource: name, Dir: oss.ExecDir(),
					ProxyAddress: task.ProxyAddress, ProxyIgnore: task.ProxyIgnore,
					Output: task.Output, ErrOutput: task.ErrOutput,
				})
				if err != nil {
					return err
				}
				child.tools = task.tools
				filename, _, err = download(ctx, child, visiting)
				child.Close()
				if err != nil {
					return fmt.Errorf("安装依赖 %s 失败: %w", name, err)
				}
				if err := ensureExecutable(filename); err != nil {
					return err
				}
			}
			task.tools[info.Local] = filename
		}
		task.tools[name] = filename
	}
	return nil
}

func selectDownloader(op *Task) (downloader, error) {
	for _, d := range downloaders {
		if d.Match(op.Resource) {
			return d, nil
		}
	}
	return nil, fmt.Errorf("资源不存在: %s", op.Resource)
}

func downloadURL(raw string) (*url.URL, bool) {
	u, err := url.Parse(raw)
	return u, err == nil && u.Hostname() != "" && (u.Scheme == "http" || u.Scheme == "https")
}

// runDownloadTool 执行非交互下载工具，进度与诊断统一写任务的诊断通道。
func runDownloadTool(ctx context.Context, op *Task, filename, name string, args []string) error {
	cmd := exec.CommandContext(ctx, filename, args...)
	out := op.ErrorWriter()
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, out, out
	if err := cmd.Run(); err != nil {
		return errors.Join(ctx.Err(), fmt.Errorf("%s 下载失败: %w", name, err))
	}
	return nil
}

// finishDownloadFile 发布缓存中的完整文件，保留已有目标的权限。
func finishDownloadFile(ctx context.Context, op *Task, output string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if info, err := os.Stat(op.Filename()); err == nil {
		if err := os.Chmod(output, info.Mode().Perm()); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := renameDownload(ctx, output, op.Filename()); err != nil {
		return err
	}
	if err := os.RemoveAll(op.CacheDir); err != nil {
		op.Errorf("警告: 下载完成, 缓存清理失败: %v\n", err)
	}
	return nil
}

func renameDownload(ctx context.Context, src, dst string) error {
	err := os.Rename(src, dst)
	for retry := 0; err != nil && retry < 10; retry++ {
		if waitErr := WaitDownload(ctx, 500*time.Millisecond); waitErr != nil {
			return waitErr
		}
		err = os.Rename(src, dst)
	}
	return err
}

func WaitDownload(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// DownloadFile 供输出单个文件的下载器共用，目录下载由对应下载器处理。
func DownloadFile(ctx context.Context, op *Task, run func(context.Context, *Task) error) (string, bool, error) {
	if err := ctx.Err(); err != nil {
		return "", false, err
	}
	op.Ctx = ctx
	filename := op.Filename()
	if op.exists() {
		return filename, true, nil
	}
	if err := run(ctx, op); err != nil {
		return "", false, err
	}
	return filename, false, nil
}

// Install 下载用于执行的程序，并修复复用文件的执行权限。
func Install(ctx context.Context, config *Config) (string, bool, error) {
	filename, exist, err := MustDownload(ctx, config)
	if err != nil {
		return "", false, err
	}
	if err := ensureExecutable(filename); err != nil {
		return "", false, err
	}
	return filename, exist, nil
}

func ensureExecutable(filename string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	info, err := os.Stat(filename)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("安装目标不是普通文件: %s", filename)
	}
	if info.Mode().Perm()&0111 != 0111 {
		return os.Chmod(filename, info.Mode().Perm()|0111)
	}
	return nil
}
