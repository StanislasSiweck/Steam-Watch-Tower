package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
	"watch_tower/bot"
	"watch_tower/config"
	"watch_tower/database"
	"watch_tower/monitor"
	"watch_tower/pkg/vars"
	"watch_tower/repository"

	"github.com/go-co-op/gocron/v2"
)

func main() {
	log.Printf("steam watch tower %s (commit %s)", vars.Version, vars.Commit)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(fmt.Errorf("load config: %w", err))
	}

	db, err := database.Connect(cfg.MySQLDSN)
	if err != nil {
		log.Fatal(fmt.Errorf("connect database: %w", err))
	}
	defer database.Close(db)

	if err := database.Migrate(db); err != nil {
		log.Fatal(fmt.Errorf("migrate database: %w", err))
	}
	session := bot.NewSession(cfg.DiscordToken)
	repos := repository.New(db, cfg.QueryTimeout)
	moni := monitor.New(repos.Server, repos.ServerInfo, cfg.QueryTimeout)

	discord := bot.New(cfg, repos, moni, session)
	if err := discord.Open(); err != nil {
		log.Fatal(fmt.Errorf("open discord: %w", err))
	}
	defer discord.Close()

	s, _ := gocron.NewScheduler(gocron.WithLocation(time.UTC))
	defer func() {
		_ = s.Shutdown()
	}()

	_, err = s.NewJob(
		gocron.CronJob(cfg.RefreshSchedule, false),
		gocron.NewTask(discord.Refresh),
		gocron.WithContext(ctx),
		gocron.WithStartAt(gocron.WithStartImmediately()),
	)
	if err != nil {
		log.Fatal(fmt.Errorf("invalid REFRESH_SCHEDULE (%q): %w", cfg.RefreshSchedule, err))
	}
	s.Start()

	log.Printf("steam watch tower started (refresh: %s) — Ctrl+C to stop", cfg.RefreshSchedule)
	<-ctx.Done()

	log.Println("shutting down…")
}
