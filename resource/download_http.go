package resource

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/injoyai/goutil/str/bar"
)

type httpDownloader struct{}

func (httpDownloader) Dependencies(*Task) ([]string, error) {
	return nil, nil
}

// Match 接收前面的下载器均不匹配的 URL 或资源名。
func (httpDownloader) Match(resource string) bool {
	return true
}

func (httpDownloader) Download(ctx context.Context, op *Task) (string, bool, error) {
	return DownloadFile(ctx, op, func(ctx context.Context, op *Task) error {
		if u, err := url.Parse(op.Resource); err == nil && u.Host != "" {
			return op.Download()
		}
		var urls []string
		for _, u := range GetUrls() {
			urls = append(urls, u.Format(op.Resource))
		}
		return DownloadURLs(op, urls, nil)
	})
}

// DownloadURLs 按顺序尝试镜像地址，沿用资源自定义的安装处理函数。
func DownloadURLs(op *Task, urls []string, handler Handler) error {
	if len(urls) == 0 {
		return errors.New("没有可用的下载地址")
	}
	var err, retryErr error
	for i, u := range urls {
		if err := op.Ctx.Err(); err != nil {
			return err
		}
		op.SetURL(u)
		if err = op.Download(handler); err == nil {
			return nil
		}
		if IsRetryable(err) {
			retryErr = err
		} else {
			var status *HTTPError
			if !errors.As(err, &status) {
				return err
			}
		}
		if i+1 < len(urls) {
			op.Errorln("下载失败, 尝试下一个地址:", err)
		}
		if i+1 < len(urls) && IsRetryable(err) {
			if err := WaitDownload(op.Ctx, 2*time.Second); err != nil {
				return err
			}
		}
	}
	if retryErr != nil {
		return retryErr
	}
	return err
}

func (this *Task) Download(h ...Handler) error {
	if err := this.Ctx.Err(); err != nil {
		return err
	}
	fmt.Fprintln(this.ErrorWriter(), this)
	if len(h) > 0 && h[0] != nil {
		return h[0](this)
	}
	return this.DownloadTo(this.Filename())
}

func (this *Task) DownloadTo(filename string) error {
	_, err := downloadHTTPFile(this.Ctx, this.Client, this.URL(), filename, true, this.ErrorWriter())
	return err
}

// DownloadHTTPFile 只在完整写入并关闭文件后替换目标，失败时保留原文件。
// 公开入口不再写进程输出，进度目标由包内实现决定。
func DownloadHTTPFile(ctx context.Context, client *http.Client, raw, filename string, progress bool) (int64, error) {
	return downloadHTTPFile(ctx, client, raw, filename, progress, io.Discard)
}

// downloadHTTPFile 将进度写 progressWriter，nil 表示丢弃。
func downloadHTTPFile(ctx context.Context, client *http.Client, raw, filename string, progress bool, progressWriter io.Writer) (int64, error) {
	if progressWriter == nil {
		progressWriter = io.Discard
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, NetworkError(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, &HTTPError{StatusCode: resp.StatusCode, URL: raw}
	}
	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		return 0, err
	}
	f, err := os.CreateTemp(filepath.Dir(filename), ".i-download-*.part")
	if err != nil {
		return 0, err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	var reader io.Reader = resp.Body
	if progress && resp.ContentLength > 0 {
		p := &httpProgress{bar: bar.New(resp.ContentLength).SetWriter(progressWriter)}
		defer func() {
			if !p.bar.Closed() {
				p.bar.Close()
			}
		}()
		reader = io.TeeReader(reader, p)
	}
	n, err := io.Copy(f, reader)
	if err != nil {
		return n, NetworkError(err)
	}
	if err := f.Close(); err != nil {
		return n, err
	}
	if err := ctx.Err(); err != nil {
		return n, err
	}
	mode := os.FileMode(0644)
	if info, err := os.Stat(filename); err == nil {
		mode = info.Mode().Perm()
	} else if !errors.Is(err, os.ErrNotExist) {
		return n, err
	}
	if err := os.Chmod(f.Name(), mode); err != nil {
		return n, err
	}
	return n, renameDownload(ctx, f.Name(), filename)
}

type httpProgress struct {
	bar  *bar.Bar
	last time.Time
}

func (p *httpProgress) Write(data []byte) (int, error) {
	p.bar.Add(int64(len(data)))
	if time.Since(p.last) >= 100*time.Millisecond || p.bar.Final() {
		p.bar.Flush()
		p.last = time.Now()
	}
	return len(data), nil
}
