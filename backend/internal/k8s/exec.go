package k8s

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/remotecommand"

	"k8s-ui-admin/internal/model"
)

var Upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// terminalResize 实现 remotecommand.TerminalSizeQueue，
// 消费前端通过二进制帧发来的终端尺寸变更（{"cols":x,"rows":y}），驱动远端 PTY 调整窗口大小
type terminalResize struct {
	resizeCh chan remotecommand.TerminalSize
}

func (r *terminalResize) Next() *remotecommand.TerminalSize {
	size, ok := <-r.resizeCh
	if !ok {
		return nil
	}
	return &size
}

func ExecPod(ctx context.Context, cluster *model.Cluster, namespace, podName, container string, command []string, conn *websocket.Conn) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	config, err := buildConfig(cluster)
	if err != nil {
		return err
	}

	req := client.CoreV1().RESTClient().Post().
		Resource("pods").
		Name(podName).
		Namespace(namespace).
		SubResource("exec").
		VersionedParams(&corev1.PodExecOptions{
			Container: container,
			Command:   command,
			Stdin:     true,
			Stdout:    true,
			Stderr:    true,
			TTY:       true,
		}, scheme.ParameterCodec)

	exec, err := remotecommand.NewSPDYExecutor(config, "POST", req.URL())
	if err != nil {
		return err
	}

	stdinReader, stdinWriter := io.Pipe()

	// 尺寸变更通道（带缓冲，避免执行器未消费时阻塞读协程）
	resizeCh := make(chan remotecommand.TerminalSize, 8)

	go func() {
		defer stdinWriter.Close()
		for {
			// 按消息类型区分：二进制帧为终端尺寸控制指令，文本帧为终端 stdin 输入
			messageType, message, err := conn.ReadMessage()
			if err != nil {
				return
			}
			if len(message) == 0 {
				continue
			}
			if messageType == websocket.BinaryMessage {
				var dims struct {
					Cols int `json:"cols"`
					Rows int `json:"rows"`
				}
				if json.Unmarshal(message, &dims) == nil && dims.Cols > 0 && dims.Rows > 0 {
					select {
					case resizeCh <- remotecommand.TerminalSize{
						Width:  uint16(dims.Cols),
						Height: uint16(dims.Rows),
					}:
					default:
					}
				}
				continue
			}
			stdinWriter.Write(message)
		}
	}()

	err = exec.StreamWithContext(ctx, remotecommand.StreamOptions{
		Stdin:             stdinReader,
		Stdout:            &wsWriter{conn: conn},
		Stderr:            &wsWriter{conn: conn},
		Tty:               true,
		TerminalSizeQueue: &terminalResize{resizeCh: resizeCh},
	})

	if err != nil {
		log.Printf("exec error: %v", err)
	}

	return err
}

type wsWriter struct {
	conn *websocket.Conn
}

func (w *wsWriter) Write(p []byte) (int, error) {
	err := w.conn.WriteMessage(websocket.TextMessage, p)
	if err != nil {
		return 0, err
	}
	return len(p), nil
}
