package tests

import (
	"context"
	"time"

	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
)

type MockScrobbleRepo struct {
	RecordedScrobbles []model.Scrobble
	History           model.ScrobbleHistory
	HistoryCount      int64
	TotalsByArtist    model.ScrobbleTotals
	TotalsByAlbum     model.ScrobbleTotals
	TotalsBySong      model.ScrobbleTotals
	Err               error
	ctx               context.Context
}

func (m *MockScrobbleRepo) RecordScrobble(fileID string, submissionTime time.Time) error {
	if m.Err != nil {
		return m.Err
	}
	user, _ := request.UserFrom(m.ctx)
	m.RecordedScrobbles = append(m.RecordedScrobbles, model.Scrobble{
		MediaFileID:    fileID,
		UserID:         user.ID,
		SubmissionTime: submissionTime,
	})
	return nil
}

func (m *MockScrobbleRepo) GetHistory(from, to time.Time, options ...model.QueryOptions) (model.ScrobbleHistory, error) {
	if m.Err != nil {
		return nil, m.Err
	}
	return m.History, nil
}

func (m *MockScrobbleRepo) CountHistory(from, to time.Time, options ...model.QueryOptions) (int64, error) {
	if m.Err != nil {
		return 0, m.Err
	}
	return m.HistoryCount, nil
}

func (m *MockScrobbleRepo) GetTotalByArtist(from, to time.Time, options ...model.QueryOptions) (model.ScrobbleTotals, error) {
	if m.Err != nil {
		return nil, m.Err
	}
	return m.TotalsByArtist, nil
}

func (m *MockScrobbleRepo) GetTotalByAlbum(from, to time.Time, options ...model.QueryOptions) (model.ScrobbleTotals, error) {
	if m.Err != nil {
		return nil, m.Err
	}
	return m.TotalsByAlbum, nil
}

func (m *MockScrobbleRepo) GetTotalBySong(from, to time.Time, options ...model.QueryOptions) (model.ScrobbleTotals, error) {
	if m.Err != nil {
		return nil, m.Err
	}
	return m.TotalsBySong, nil
}
