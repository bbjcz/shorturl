package db

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
)

type database struct {
	sqldb     *sql.DB
	addStmt   *sql.Stmt
	queryStmt *sql.Stmt
	clearStmt *sql.Stmt
	rdb       *redis.Client
	timeAfter int64
	duration  time.Duration
}

var ctx = context.Background()

func (s *database) getDur(id int64) time.Duration {
	addTime := time.UnixMilli((id >> 22) + s.timeAfter)
	expireTime := addTime.Add(s.duration)
	dur := time.Until(expireTime)
	if dur < 0 {
		dur = 0
	}
	return dur
}

func (s *database) Add(id int64, url string) error {
	_, err := s.addStmt.Exec(id, url)
	return err
}

func (s *database) QuerySql(id int64) (string, error) {
	rows := s.queryStmt.QueryRow(id)
	var url string
	err := rows.Scan(&url)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		} else {
			return "", err
		}
	}
	return url, nil
}

func (s *database) Query(id int64) (string, error) {
	ids := strconv.FormatInt(id, 10)
	url, err := s.rdb.Get(ctx, ids).Result()
	if err != nil {
		if err == redis.Nil {
			url, err = s.QuerySql(id)
			if err != nil {
				return "", nil
			}
			dur := time.Hour
			if url != "" {
				if s.duration <= 0 {
					dur = 0
				} else {
					dur = s.getDur(id)
					if dur <= 0 {
						dur = time.Hour
						url = ""
					}
				}
			}

			if err := s.rdb.Set(ctx, ids, url, dur).Err(); err != nil {
				return "", err
			}
		} else {
			return "", err
		}
	}
	return url, nil
}

func (s *database) Clear() error {
	line := time.Now().Add(-s.duration).UnixMilli()
	tmp := line - s.timeAfter
	_, err := s.clearStmt.Exec(tmp << 22)
	return err
}

func (s *database) Close() error {
	if err := s.addStmt.Close(); err != nil {
		return err
	}
	if err := s.queryStmt.Close(); err != nil {
		return err
	}
	if err := s.clearStmt.Close(); err != nil {
		return err
	}
	return s.sqldb.Close()
}

func (s *database) ClearOnTimer(period time.Duration) {
	t := time.NewTicker(period)
	go func() {
		for range t.C {
			err := s.Clear()
			if err != nil {
				panic(err)
			}
		}
	}()
}

func NewDB(password string, sqlHost string, redisHost string,
	timeAfter time.Time, duration time.Duration) (*database, error) {
	dsn := fmt.Sprintf("root:%s@tcp(%s)/url?charset=utf8mb4&parseTime=True&loc=Local",
		password, sqlHost)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(100)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(time.Hour)

	if err := db.Ping(); err != nil {
		return nil, err
	}

	addStmt, err := db.Prepare("insert into short_url values (?, ?)")
	if err != nil {
		return nil, err
	}

	queryStmt, err := db.Prepare("select url from short_url where id = ?")
	if err != nil {
		return nil, err
	}

	clearStmt, err := db.Prepare("delete from short_url where id < ?")
	if err != nil {
		return nil, err
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:         redisHost,
		PoolSize:     100,
		MinIdleConns: 10,
	})

	if _, err := rdb.Ping(ctx).Result(); err != nil {
		return nil, err
	}

	tmp := database{
		sqldb:     db,
		addStmt:   addStmt,
		queryStmt: queryStmt,
		clearStmt: clearStmt,
		rdb:       rdb,
		timeAfter: timeAfter.UnixMilli(),
		duration:  duration,
	}

	if duration > 0 {
		tmp.ClearOnTimer(time.Minute)
	}

	return &tmp, nil
}
