package gateway

import "github.com/wander4747/eda/internal/entity"

type TransactionGateway interface {
	Create(transaction *entity.Transaction) error
}
