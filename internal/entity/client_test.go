package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateNewClient(t *testing.T) {
	client, err := NewClient("Wander Douglas", "wander@dev.com")
	assert.Nil(t, err)
	assert.NotNil(t, client)
	assert.Equal(t, "Wander Douglas", client.Name)
	assert.Equal(t, "wander@dev.com", client.Email)
}

func TestCreateNewClientWhenArgsAreInvalid(t *testing.T) {
	client, err := NewClient("", "")
	assert.NotNil(t, err)
	assert.Nil(t, client)
}

func TestCreateNewClientWithInvalidEmail(t *testing.T) {
	client, err := NewClient("Wander Douglas", "invalid-email")
	assert.NotNil(t, err)
	assert.Nil(t, client)
	assert.Equal(t, "invalid email format", err.Error())
}

func TestCreateNewClientWithEmptyEmail(t *testing.T) {
	client, err := NewClient("Wander Douglas", "")
	assert.NotNil(t, err)
	assert.Nil(t, client)
	assert.Equal(t, "email is required", err.Error())
}

func TestUpdateClient(t *testing.T) {
	client, _ := NewClient("Wander Douglass", "wander@dev.com")
	err := client.Update("Wander Douglas", "wander@dev.com")
	assert.Nil(t, err)
	assert.Equal(t, "Wander Douglas", client.Name)
	assert.Equal(t, "wander@dev.com", client.Email)
}

func TestUpdateClientWithInvalidArgs(t *testing.T) {
	client, _ := NewClient("Wander Douglass", "wander@dev.com")
	err := client.Update("", "wander@dev.com")
	assert.Error(t, err, "name is required")
}

func TestAddAccountToClient(t *testing.T) {
	client, _ := NewClient("Wander Douglass", "wander@dev.com")
	account := NewAccount(client)
	err := client.AddAccount(account)
	assert.Nil(t, err)
	assert.Equal(t, 1, len(client.Accounts))
}

func TestAddAccountToClientError(t *testing.T) {
	client, _ := NewClient("Wander Douglass", "wander@dev.com")
	client2, _ := NewClient("Wander Douglass", "wander@dev.com")

	account2 := NewAccount(client2)
	err := client.AddAccount(account2)
	assert.Error(t, err)
}
