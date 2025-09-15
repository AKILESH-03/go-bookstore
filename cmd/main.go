package main

import (
	"github.com/akil/go-bookstore/bookstore"
	_ "github.com/jinzhu/gorm/dialects/mysql"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {

	l := zerolog.Logger{}
	conn, err := sqlx.Connect("postgres", "")
	if err != nil {
		log.Error().Err(err).Msg("error connecting to database")
	}

	store := bookstore.NewStore(l, conn)
	svc := bookstore.NewService(l, store)
	svr := bookstore.NewServer(l, svc)
	svr.InitServer()
}
