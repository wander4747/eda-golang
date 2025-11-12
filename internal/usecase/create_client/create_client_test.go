package create_client

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/wander4747/eda/internal/entity"
)

type ClientGatewayMock struct {
	mock.Mock
}

func (m *ClientGatewayMock) Save(client *entity.Client) error {
	args := m.Called(client)
	return args.Error(0)
}

func (m *ClientGatewayMock) Get(id string) (*entity.Client, error) {
	args := m.Called(id)
	return args.Get(0).(*entity.Client), args.Error(1)
}

func TestCreateClientUseCaseExecute(t *testing.T) {
	m := &ClientGatewayMock{}
	m.On("Save", mock.Anything).Return(nil)
	uc := NewCreateClientUseCase(m)

	output, err := uc.Execute(CreateClientInputDTO{
		Name:  "Wander Douglas",
		Email: "wander@dev.com",
	})
	assert.Nil(t, err)
	assert.NotNil(t, output)
	assert.NotEmpty(t, output.ID)
	assert.Equal(t, "Wander Douglas", output.Name)
	assert.Equal(t, "wander@dev.com", output.Email)
	m.AssertExpectations(t)
	m.AssertNumberOfCalls(t, "Save", 1)
}

func TestCreateClientUseCaseExecuteErrorCreateClient(t *testing.T) {
	m := &ClientGatewayMock{}
	uc := NewCreateClientUseCase(m)

	_, err := uc.Execute(CreateClientInputDTO{
		Name:  "Wander Douglas",
		Email: "wander@",
	})
	assert.Error(t, err)
}

func TestCreateClientUseCaseExecuteErrorSave(t *testing.T) {
	m := &ClientGatewayMock{}
	m.On("Save", mock.Anything).Return(errors.New("error"))
	uc := NewCreateClientUseCase(m)

	_, err := uc.Execute(CreateClientInputDTO{
		Name:  "Wander Douglas",
		Email: "wander@dev.com",
	})
	assert.Error(t, err)
}
