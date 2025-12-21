package utils

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)


type OTPData struct {
    Code     string
    Attempts int
}

func SaveOTPToRedis(rdb *redis.Client, userID uuid.UUID, otp string) error {
    ctx := context.Background()
    key := fmt.Sprintf("otp:%s", userID.String())

    err := rdb.HSet(ctx, key, map[string]interface{}{
        "code":     otp,
        "attempts": 0,
    }).Err()
    if err != nil {
        return fmt.Errorf("gagal menyimpan OTP: %w", err)
    }

    if err := rdb.Expire(ctx, key, 10*time.Minute).Err(); err != nil {
        return fmt.Errorf("gagal mengatur TTL: %w", err)
    }

    return nil
}

func GetOTP(client *redis.Client, userID string) (*OTPData, error) {
    key := "otp:" + userID
    data, err := client.HGetAll(context.Background(), key).Result()
    if err != nil || len(data) == 0 {
        return nil, errors.New("otp tidak ditemukan")
    }
    attempts, _ := strconv.Atoi(data["attempts"])
    return &OTPData{
        Code:     data["code"],
        Attempts: attempts,
    }, nil
}


func SaveOTP(client *redis.Client, userID string, code string) error {
    return client.HSet(context.Background(), "otp:"+userID, map[string]interface{}{
        "code":     code,
        "attempts": 0,
    }).Err()
}

func IncrementOTPAttempts(client *redis.Client, userID string) error {
    return client.HIncrBy(context.Background(), "otp:"+userID, "attempts", 1).Err()
}

func DeleteOTP(client *redis.Client, userID string) error {
    return client.Del(context.Background(), "otp:"+userID).Err()
}
