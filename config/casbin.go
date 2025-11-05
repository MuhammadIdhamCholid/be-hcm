package config

import (
	"fmt"
	"log"

	"github.com/casbin/casbin/v2"
	gormAdapter "github.com/casbin/gorm-adapter/v3"
	"gorm.io/gorm"
)

var Enforcer *casbin.Enforcer

func InitCasbin(db *gorm.DB) *casbin.Enforcer {

	adapter, err := gormAdapter.NewAdapterByDB(db)
	if err != nil {
		log.Fatalf("Failed to initialize casbin adapter: %v", err)
	}

	enforcer, err := casbin.NewEnforcer("config/casbin_model.conf", adapter)
	if err != nil {
		log.Fatalf("Failed to initialize casbin enforcer: %v", err)
	}

	err = enforcer.LoadPolicy()
	if err != nil {
		log.Fatalf("Failed to load casbin policy: %v", err)
	}

	fmt.Println("✅ Casbin initialized successfully")
	return enforcer
}
