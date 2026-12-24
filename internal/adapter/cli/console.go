package cli

import (
	"bufio"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"turtle/internal/application"
	"turtle/internal/domain/game"
)

func Run(ctx context.Context, handle func(context.Context, application.Message) application.Result) error {
	fmt.Println("每行输入 群名 用户 消息，例如 A 张三 开始游戏")
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		f := strings.SplitN(scanner.Text(), " ", 3)
		if len(f) != 3 {
			fmt.Println("格式：群名 用户 消息")
			continue
		}
		c, cancel := context.WithTimeout(ctx, 45*time.Second)
		res := handle(c, application.Message{ID: rand.Text(), Group: "cli:" + f[0], User: f[1], Text: f[2], Mentioned: true})
		cancel()
		if res.Err != nil {
			switch {
			case errors.Is(res.Err, context.DeadlineExceeded):
				fmt.Println("判题超时，请检查网络和 HTTPS_PROXY。")
			case errors.Is(res.Err, game.ErrInvalid):
				fmt.Println("判题格式无效，请重试。")
			default:
				fmt.Println("处理失败，请检查模型登录、网络及存储配置。")
			}
			continue
		}
		fmt.Println(res.Reply)
	}
	return scanner.Err()
}
