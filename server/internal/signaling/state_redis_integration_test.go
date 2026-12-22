//go:build integration

package signaling

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestDeviceStateIntegrationTwoPods(t *testing.T) {
	redisURL := os.Getenv("TEST_REDIS_URL")
	if redisURL == "" {
		t.Skip("TEST_REDIS_URL not set")
	}

	ctx := context.Background()
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		t.Fatal(err)
	}
	client := redis.NewClient(opts)
	defer func() { _ = client.Close() }()

	t.Cleanup(func() {
		for _, pattern := range []string{"digits:device:*", "digits:line-devices:test-*"} {
			iter := client.Scan(ctx, 0, pattern, 100).Iterator()
			for key := range iter.Vals(ctx) {
				_ = client.Del(ctx, key)
			}
		}
	})

	dsA := NewDeviceState(client, "pod-a")
	dsA.SetOnline(ctx, "test-5551234", DevicePresence{
		HardwareID:      "hw-int-1",
		PiVersion:       "2.0.0",
		FirmwareVersion: "1.0.0",
		RemoteAddr:      "192.168.1.10",
	})

	dsB := NewDeviceState(client, "pod-b")
	if !dsB.IsOnline(ctx, "test-5551234") {
		t.Fatal("pod B should see device as online")
	}

	all := dsB.AllDeviceInfo(ctx, "test-5551234")
	if len(all) == 0 {
		t.Fatal("pod B should see device info")
	}
	info := all[0]
	if info.PiVersion != "2.0.0" {
		t.Errorf("PiVersion = %q, want %q", info.PiVersion, "2.0.0")
	}

	dsA.SetOffline(ctx, "test-5551234", "hw-int-1")
	if dsB.IsOnline(ctx, "test-5551234") {
		t.Fatal("pod B should see device as offline after unregister")
	}
}

func TestDeviceStateTTLExpiryIntegration(t *testing.T) {
	redisURL := os.Getenv("TEST_REDIS_URL")
	if redisURL == "" {
		t.Skip("TEST_REDIS_URL not set")
	}

	ctx := context.Background()
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		t.Fatal(err)
	}
	client := redis.NewClient(opts)
	defer func() { _ = client.Close() }()

	t.Cleanup(func() {
		_ = client.Del(ctx, "digits:device:hw-ttl-1")
		_ = client.Del(ctx, "digits:line-devices:test-ttl-5551234")
	})

	ds := NewDeviceState(client, "pod-ttl")
	ds.SetOnline(ctx, "test-ttl-5551234", DevicePresence{HardwareID: "hw-ttl-1"})

	ttl, err := client.TTL(ctx, "digits:device:hw-ttl-1").Result()
	if err != nil {
		t.Fatal(err)
	}
	if ttl < 80*time.Second || ttl > 91*time.Second {
		t.Errorf("TTL = %v, expected ~90s", ttl)
	}
}
