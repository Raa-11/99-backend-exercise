package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"
	user2 "user/business/user"
	"user/presentation"
	"user/repository/user"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

func main() {

	/* load config */

	cfg := loadConfig()

	fmt.Printf("Config: %+v\n", cfg)

	/* log */

	log := zerolog.New(os.Stdout)

	/* connection database */

	connDB, err := pgxpool.New(context.Background(), cfg.DBPathIndex())
	if err != nil {
		log.Fatal().Msgf("opening sql connection : %v", err.Error())
	}
	connDB.Config().MaxConnLifetime = time.Duration(cfg.PGConnLifetime) * time.Minute
	connDB.Config().MaxConnIdleTime = time.Duration(cfg.PGConnIdle) * time.Minute
	connDB.Config().MaxConns = int32(cfg.PGConnMax)

	if err := connDB.Ping(context.Background()); err != nil {
		log.Fatal().Msgf("ping database : %v", err.Error())
	}

	query := `
    CREATE TABLE IF NOT EXISTS users (
        id SERIAL PRIMARY KEY,
        name VARCHAR(100) NOT NULL,
        created_at TIMESTAMP NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMP NOT NULL DEFAULT NOW()
    );`

	_, err = connDB.Exec(context.Background(), query)
	if err != nil {
		log.Fatal().Msgf("creating table : %v", err.Error())
	}

	/* repository */

	userRepo, err := user.NewUserRepository(connDB)
	if err != nil {
		log.Fatal().Msgf("creating user repository : %v", err.Error())
	}

	/* business */

	userService, err := user2.NewUserService(user2.Config{UserRepository: userRepo})
	if err != nil {
		log.Fatal().Msgf("creating user service : %v", err.Error())
	}

	/* presentation */

	httpServer, err := presentation.NewPresenter(presentation.PresenterConfig{
		Port:     fmt.Sprintf("%v", cfg.AppPort),
		Hostname: cfg.AppHostname,
		Dependency: &presentation.Dependency{
			UserService: userService,
		},
	})
	if err != nil {
		log.Fatal().Msgf("creating presentation service : %v", err.Error())
	}

	/* running HTTP SERVER */

	go func(svr *http.Server) {
		if err := svr.ListenAndServe(); err != nil {
			log.Fatal().Msgf("http server listen : %v", err.Error())
		}
	}(httpServer)
	log.Info().Msgf("http server listen : %v", httpServer.Addr)

	wait := gracefulShutdown(context.Background(), 5*time.Second, map[string]operation{
		"db": func(ctx context.Context) error {
			connDB.Close()
			return nil
		},
	})

	<-wait
	log.Info().Msgf("application shutdown complete")
}
