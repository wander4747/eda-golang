package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/wander4747/eda/internal/database"
	"github.com/wander4747/eda/internal/event"
	"github.com/wander4747/eda/internal/usecase/create_account"
	"github.com/wander4747/eda/internal/usecase/create_client"
	"github.com/wander4747/eda/internal/usecase/create_transaction"
	"github.com/wander4747/eda/internal/web"
	"github.com/wander4747/eda/internal/web/webserver"
	"github.com/wander4747/eda/pkg/events"
)

func main() {
	db, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8&parseTime=True&loc=Local", "root", "root", "eda_mysql", "3306", "wallet"))
	if err != nil {
		panic(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		panic(err)
	}

	fmt.Println("Conectado ao banco com sucesso!")

	eventDispatcher := events.NewEventDispatcher()
	//eventDispatcher.Register("TransactionCreated", handler)

	clientDb := database.NewClientDB(db)
	accountDb := database.NewAccountDB(db)
	transactionDb := database.NewTransactionDB(db)

	transactionCreatedEvent := event.NewTransactionCreated()

	createClientUsecase := create_client.NewCreateClientUseCase(clientDb)
	createAccountUsecase := create_account.NewCreateAccountUseCase(accountDb, clientDb)
	createTransactionUsecase := create_transaction.NewCreateTransactionUseCase(
		transactionDb,
		accountDb,
		eventDispatcher,
		transactionCreatedEvent,
	)

	server := webserver.NewWebServer(":1234")

	clientHandler := web.NewWebClientHandler(*createClientUsecase)
	accountHandler := web.NewWebAccountHandler(*createAccountUsecase)
	transactionHandler := web.NewWebTransactionHandler(*createTransactionUsecase)

	server.AddHandler("/clients", clientHandler.CreateClient)
	server.AddHandler("/accounts", accountHandler.CreateAccount)
	server.AddHandler("/transactions", transactionHandler.CreateTransaction)

	fmt.Println("Server is running")
	server.Start()
}
