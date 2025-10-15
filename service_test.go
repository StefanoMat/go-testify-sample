package tax

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockRepository struct {
	mock.Mock
}

func (m *MockLogsRepository) SaveLog(message string) error {
	args := m.Called(message)
	return args.Error(0)
}


func (m *MockRepository) SaveTax(amount float64) error {
	args := m.Called(amount)
	return args.Error(0)
}

func TestCalculateTaxAndSave_HigherThan1000_ReturnsSuccess(t *testing.T) {
	amount := 1100.0
	mockRepo := new(MockRepository)
	service := NewService(mockRepo)
	mockRepo.On("SaveTax", 10.0).Return(nil).Once()

	err := service.CalculateTaxAndSave(amount)
	assert.NoError(t, err)
}

func TestCalculateTaxAndSave_LessThan1000_ReturnsSuccess(t *testing.T) {
	amount := 900.0
	mockRepo := new(MockRepository)
	service := NewService(mockRepo)
	mockRepo.On("SaveTax", 5.0).Return(nil).Once()

	err := service.CalculateTaxAndSave(amount)
	assert.NoError(t, err)
}

func TestCalculateTaxAndSave_HigherThan20000_ReturnsSuccess(t *testing.T) {
	amount := 20000.0
	mockRepo := new(MockRepository)
	service := NewService(mockRepo)
	mockRepo.On("SaveTax", 20.0).Return(nil).Once()

	err := service.CalculateTaxAndSave(amount)
	assert.NoError(t, err)
}

func TestCalculateTaxAndSave_RepositoryError_InvalidAmount_ReturnsError(t *testing.T) {
	amount := 0.0
	mockRepo := new(MockRepository)
	service := NewService(mockRepo)

	err := service.CalculateTaxAndSave(amount)
	assert.Error(t, err)
	assert.EqualError(t,err, "amount must be greater than 0")
	mockRepo.AssertNotCalled(t, "SaveTax", mock.Anything)
}