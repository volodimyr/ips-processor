//go:build unit
// +build unit
package main

import (
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestServiceSync_Start(t *testing.T) {
	t.Run("success path", func(t *testing.T) {
		mockRepo := &MockRepository{}
		conf := Conf{path: "ips_test.txt", outPath: "summary_test.txt"}

		mockRepo.On("IncrementIPCounts", mock.Anything, mock.Anything).
			Return(nil).Once()

		service := NewServiceSync(conf, mockRepo)
		ctx := NewContext()

		err := service.Start(ctx)
		require.NoError(t, err)

		mockRepo.AssertExpectations(t)

		_ = os.Remove(conf.OutPath())
	})

	t.Run("increment fails", func(t *testing.T) {
		mockRepo := &MockRepository{}
		conf := Conf{path: "ips_test.txt", outPath: "summary_test.txt"}

		mockRepo.On("IncrementIPCounts", mock.Anything, mock.Anything).
			Return(errors.New("increment error")).Once()

		service := NewServiceSync(conf, mockRepo)
		ctx := NewContext()

		err := service.Start(ctx)
		require.Error(t, err)
		require.Contains(t, err.Error(), "increment ips failed")

		mockRepo.AssertExpectations(t)
	})
}
