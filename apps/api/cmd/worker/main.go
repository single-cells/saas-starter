package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/resend/resend-go/v2"
)

type emailJob struct {
	Email string `json:"email"`
	Kind  string `json:"kind"`
	URL   string `json:"url"`
}

func main() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "redis:6379"
	}
	client := redis.NewClient(&redis.Options{Addr: addr})
	defer client.Close()
	ctx := context.Background()
	for {
		result, err := client.BRPop(ctx, 5*time.Second, "jobs:email").Result()
		if err == redis.Nil {
			continue
		}
		if err != nil {
			log.Printf("worker queue error: %v", err)
			time.Sleep(2 * time.Second)
			continue
		}
		var job emailJob
		if err := json.Unmarshal([]byte(result[1]), &job); err != nil {
			log.Printf("invalid email job: %v", err)
			continue
		}
		if err := sendEmail(job); err != nil {
			log.Printf("email delivery failed, retrying: %v", err)
			_ = client.RPush(ctx, "jobs:email", result[1]).Err()
			time.Sleep(5 * time.Second)
		}
	}
}

func sendEmail(job emailJob) error {
	apiKey := os.Getenv("RESEND_API_KEY")
	if apiKey == "" {
		log.Printf("Resend not configured; %s link for %s: %s", job.Kind, job.Email, job.URL)
		return nil
	}
	from := os.Getenv("RESEND_FROM")
	if from == "" {
		return fmt.Errorf("RESEND_FROM is required when RESEND_API_KEY is configured")
	}
	subject := "SaaS Starter 安全链接"
	if job.Kind == "workspace_invitation" {
		subject = "邀请你加入工作空间"
	} else if job.Kind == "password_reset" {
		subject = "重置你的密码"
	}
	client := resend.NewClient(apiKey)
	_, err := client.Emails.Send(&resend.SendEmailRequest{
		From:    from,
		To:      []string{job.Email},
		Subject: subject,
		Html:    fmt.Sprintf(`<p>请点击以下安全链接继续操作：</p><p><a href="%s">%s</a></p>`, job.URL, job.URL),
		Text:    "请使用以下安全链接继续操作：\n\n" + job.URL,
	})
	return err
}
