package create_account

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/wander4747/eda/internal/entity"
	"github.com/wander4747/eda/internal/usecase/mocks"
)

func TestCreateAccountUseCase_Execute(t *testing.T) {
	client, _ := entity.NewClient("Wander Douglas", "wander@dev.com")
	clientMock := &mocks.ClientGatewayMock{}
	clientMock.On("Get", client.ID).Return(client, nil)

	accountMock := &mocks.AccountGatewayMock{}
	accountMock.On("Save", mock.Anything).Return(nil)

	uc := NewCreateAccountUseCase(accountMock, clientMock)
	inputDto := CreateAccountInputDTO{
		ClientID: client.ID,
	}
	output, err := uc.Execute(inputDto)
	assert.Nil(t, err)
	assert.NotNil(t, output.ID)

	clientMock.AssertExpectations(t)
	accountMock.AssertExpectations(t)
	clientMock.AssertNumberOfCalls(t, "Get", 1)
	accountMock.AssertNumberOfCalls(t, "Save", 1)
}

func TestCreateAccountUseCase_ExecuteErrorCreateClient(t *testing.T) {
	clientMock := &mocks.ClientGatewayMock{}

	clientMock.On("Get", mock.Anything).Return((*entity.Client)(nil), errors.New("client not found"))

	accountMock := &mocks.AccountGatewayMock{}

	uc := NewCreateAccountUseCase(accountMock, clientMock)
	inputDto := CreateAccountInputDTO{
		ClientID: "any-client-id",
	}

	output, err := uc.Execute(inputDto)

	assert.Error(t, err)
	assert.Nil(t, output)
}

func TestCreateAccountUseCase_ExecuteSaveError(t *testing.T) {
	client, _ := entity.NewClient("Wander Douglas", "wander@dev.com")
	clientMock := &mocks.ClientGatewayMock{}
	clientMock.On("Get", client.ID).Return(client, nil)

	accountMock := &mocks.AccountGatewayMock{}
	accountMock.On("Save", mock.Anything).Return(errors.New("save error"))

	uc := NewCreateAccountUseCase(accountMock, clientMock)
	inputDto := CreateAccountInputDTO{
		ClientID: client.ID,
	}
	_, err := uc.Execute(inputDto)
	assert.Error(t, err)

	clientMock.AssertExpectations(t)
	accountMock.AssertExpectations(t)
	clientMock.AssertNumberOfCalls(t, "Get", 1)
	accountMock.AssertNumberOfCalls(t, "Save", 1)
}
