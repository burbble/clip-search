package search

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/burbble/clip-search/internal/domain/entity"
	videoRepoMock "github.com/burbble/clip-search/internal/infrastructure/repository/video/mock"
	loggerMock "github.com/burbble/clip-search/pkg/logger/mock"
	"github.com/google/uuid"
)

func TestSearchService_SearchVideos(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockVideoRepo := videoRepoMock.NewMockRepository(ctrl)
	mockLogger := loggerMock.NewMockInterface(ctrl)

	service := NewSearchService(mockVideoRepo, mockLogger)

	ctx := context.Background()
	query := "test query"
	testVideos := []*entity.Video{
		{ID: uuid.MustParse("11111111-1111-1111-1111-111111111111"), Title: "Video 1"},
		{ID: uuid.MustParse("22222222-2222-2222-2222-222222222222"), Title: "Video 2"},
	}

	t.Run("successful search", func(t *testing.T) {
		expectedLimit := DefaultLimit
		expectedOffset := 0
		expectedTotal := int64(5)

		mockVideoRepo.EXPECT().Search(ctx, query, expectedLimit, expectedOffset).Return(testVideos, expectedTotal, nil).Times(1)
		mockLogger.EXPECT().Info(ctx, "Searching videos", gomock.Any(), gomock.Any(), gomock.Any()).Return().Times(1)
		mockLogger.EXPECT().Info(ctx, "Search completed", gomock.Any(), gomock.Any(), gomock.Any()).Return().Times(1)

		results, err := service.SearchVideos(ctx, query, 0, -1)
		assert.NoError(t, err)
		assert.NotNil(t, results)
		assert.Equal(t, expectedTotal, results.Total)
		assert.Equal(t, query, results.Query)
		assert.Equal(t, expectedLimit, results.Limit)
		assert.Equal(t, expectedOffset, results.Offset)
		assert.False(t, results.HasPrevious)
		assert.False(t, results.HasNext)
		assert.ElementsMatch(t, testVideos, results.Videos)
	})

	t.Run("repository returns an error", func(t *testing.T) {
		repoError := errors.New("failed to connect to DB")
		expectedLimit := DefaultLimit
		expectedOffset := 0

		mockVideoRepo.EXPECT().Search(ctx, query, expectedLimit, expectedOffset).Return(nil, int64(0), repoError).Times(1)
		mockLogger.EXPECT().Info(ctx, "Searching videos", gomock.Any(), gomock.Any(), gomock.Any()).Return().Times(1)
		mockLogger.EXPECT().Error(ctx, "Failed to search videos", gomock.Any(), gomock.Any()).Return().Times(1)

		results, err := service.SearchVideos(ctx, query, 0, -1)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to search videos")
		assert.Nil(t, results)

	})

	t.Run("limit and offset handling", func(t *testing.T) {
		tests := []struct {
			name                string
			inputLimit          int
			inputOffset         int
			expectedLimit       int
			expectedOffset      int
			totalResults        int64
			expectedHasNext     bool
			expectedHasPrevious bool
		}{
			{
				name:                "limit exceeds MaxLimit",
				inputLimit:          150,
				inputOffset:         0,
				expectedLimit:       MaxLimit,
				expectedOffset:      0,
				totalResults:        200,
				expectedHasNext:     true,
				expectedHasPrevious: false,
			},
			{
				name:                "valid limit and offset",
				inputLimit:          10,
				inputOffset:         5,
				expectedLimit:       10,
				expectedOffset:      5,
				totalResults:        20,
				expectedHasNext:     true,
				expectedHasPrevious: true,
			},
			{
				name:                "no next page",
				inputLimit:          10,
				inputOffset:         10,
				expectedLimit:       10,
				expectedOffset:      10,
				totalResults:        20,
				expectedHasNext:     false, // Changed from true, as 10 + 10 = 20, which is not less than totalResults
				expectedHasPrevious: true,
			},
			{
				name:                "no previous page",
				inputLimit:          10,
				inputOffset:         0,
				expectedLimit:       10,
				expectedOffset:      0,
				totalResults:        5,
				expectedHasNext:     false,
				expectedHasPrevious: false,
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				mockVideoRepo.EXPECT().Search(ctx, query, tc.expectedLimit, tc.expectedOffset).Return(testVideos, tc.totalResults, nil).Times(1)
				mockLogger.EXPECT().Info(ctx, "Searching videos", gomock.Any(), gomock.Any(), gomock.Any()).Return().Times(1)
				mockLogger.EXPECT().Info(ctx, "Search completed", gomock.Any(), gomock.Any(), gomock.Any()).Return().Times(1)

				results, err := service.SearchVideos(ctx, query, tc.inputLimit, tc.inputOffset)
				assert.NoError(t, err)
				assert.NotNil(t, results)
				assert.Equal(t, tc.expectedLimit, results.Limit)
				assert.Equal(t, tc.expectedOffset, results.Offset)
				assert.Equal(t, tc.expectedHasNext, results.HasNext)
				assert.Equal(t, tc.expectedHasPrevious, results.HasPrevious)
			})
		}
	})
}
