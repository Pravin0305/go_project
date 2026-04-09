package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "prepaid-billing/docs"
	"prepaid-billing/internal/config"
	"prepaid-billing/internal/database"
	"prepaid-billing/internal/handler"
	"prepaid-billing/internal/repository"
	"prepaid-billing/internal/routes"
	"prepaid-billing/internal/service"
)

// @title Prepaid Energy Billing API
// @version 1.0
// @description Backend API for prepaid energy billing (Gin + GORM + PostgreSQL).
// @BasePath /
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("sql db: %v", err)
	}
	defer sqlDB.Close()

	// repositories
	consumerRepo := repository.NewConsumerRepo(db)
	meterRepo := repository.NewMeterRepo(db)
	tariffRepo := repository.NewTariffRepo(db)
	lsRepo := repository.NewLSDataRepo(db)
	txnRepo := repository.NewTransactionRepo(db)
	rechargeRepo := repository.NewRechargeRepo(db)

	// services
	consumerSvc := service.NewConsumerService(consumerRepo)
	rechargeSvc := service.NewRechargeService(db, cfg, consumerRepo, meterRepo, rechargeRepo, txnRepo)
	procSvc := service.NewProcessingService(db, meterRepo, consumerRepo, tariffRepo, lsRepo, txnRepo)
	txnSvc := service.NewTransactionService(txnRepo)
	rechargeListSvc := service.NewRechargeListService(rechargeRepo)
	dashboardSvc := service.NewDashboardService(db)
	tariffSvc := service.NewTariffService(tariffRepo)
	consumptionDetailsSvc := service.NewConsumptionDetailsService(db)

	// handlers
	hConsumer := handler.NewConsumerHandler(consumerSvc)
	hRecharge := handler.NewRechargeHandler(rechargeSvc)
	hProc := handler.NewProcessingHandler(procSvc)
	hTxns := handler.NewTransactionHandler(txnSvc)
	hRecharges := handler.NewRechargeListHandler(rechargeListSvc)
	hMeter := handler.NewMeterHandler(meterRepo)
	hDashboard := handler.NewDashboardHandler(dashboardSvc)
	hTariff := handler.NewTariffHandler(tariffSvc)
	hConsumption := handler.NewConsumptionDetailsHandler(consumptionDetailsSvc)

	r := gin.Default()
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	routes.Register(r, routes.Handlers{
		Consumer:      hConsumer,
		Recharge:      hRecharge,
		Processing:    hProc,
		Transactions:  hTxns,
		RechargeLists: hRecharges,
		Meter:         hMeter,
		Dashboard:     hDashboard,
		Tariff:        hTariff,
		Consumption:   hConsumption,
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("server listening on :%s", port)
	log.Printf("swagger UI: http://localhost:%s/swagger/index.html", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server: %v", err)
	}
}

