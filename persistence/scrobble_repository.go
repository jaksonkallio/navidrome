package persistence

import (
	"context"
	"time"

	. "github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/model"
	"github.com/pocketbase/dbx"
)

type scrobbleRepository struct {
	sqlRepository
}

func NewScrobbleRepository(ctx context.Context, db dbx.Builder) model.ScrobbleRepository {
	r := &scrobbleRepository{}
	r.ctx = ctx
	r.db = db
	r.tableName = "scrobbles"
	r.setSortMappings(map[string]string{
		"submissionTime": "submission_time",
	})
	return r
}

func (r *scrobbleRepository) RecordScrobble(mediaFileID string, submissionTime time.Time) error {
	userID := loggedUser(r.ctx).ID
	values := map[string]interface{}{
		"media_file_id":   mediaFileID,
		"user_id":         userID,
		"submission_time": submissionTime.Unix(),
	}
	insert := Insert(r.tableName).SetMap(values)
	_, err := r.executeSQL(insert)
	return err
}

func (r *scrobbleRepository) GetHistory(from, to time.Time, options ...model.QueryOptions) (model.ScrobbleHistory, error) {
	userID := loggedUser(r.ctx).ID
	sq := Select(
		"s.media_file_id",
		"s.submission_time",
		"mf.title",
		"mf.album",
		"mf.artist",
		"mf.album_id",
		"mf.artist_id",
		"mf.duration",
	).
		From("scrobbles s").
		Join("media_file mf ON s.media_file_id = mf.id").
		Where(Eq{"s.user_id": userID}).
		Where("s.submission_time >= ?", from.Unix()).
		Where("s.submission_time < ?", to.Unix())

	if len(options) > 0 && options[0].Filters != nil {
		sq = sq.Where(options[0].Filters)
	}

	if len(options) > 0 && options[0].Sort != "" {
		sq = sq.OrderBy(r.buildSortOrder(options[0].Sort, options[0].Order))
	} else {
		sq = sq.OrderBy("s.submission_time DESC")
	}

	if len(options) > 0 {
		if options[0].Max > 0 {
			sq = sq.Limit(uint64(options[0].Max))
		}
		if options[0].Offset > 0 {
			sq = sq.Offset(uint64(options[0].Offset))
		}
	}

	type historyRow struct {
		MediaFileID    string  `db:"media_file_id"`
		SubmissionTime int64   `db:"submission_time"`
		Title          string  `db:"title"`
		Album          string  `db:"album"`
		Artist         string  `db:"artist"`
		AlbumID        string  `db:"album_id"`
		ArtistID       string  `db:"artist_id"`
		Duration       float32 `db:"duration"`
	}
	var rows []historyRow
	err := r.queryAll(sq, &rows)
	if err != nil {
		return nil, err
	}

	results := make(model.ScrobbleHistory, len(rows))
	for i, row := range rows {
		results[i] = model.ScrobbleHistoryEntry{
			MediaFileID:    row.MediaFileID,
			SubmissionTime: time.Unix(row.SubmissionTime, 0),
			Title:          row.Title,
			Album:          row.Album,
			Artist:         row.Artist,
			AlbumID:        row.AlbumID,
			ArtistID:       row.ArtistID,
			Duration:       row.Duration,
		}
	}
	return results, nil
}

func (r *scrobbleRepository) CountHistory(from, to time.Time, options ...model.QueryOptions) (int64, error) {
	userID := loggedUser(r.ctx).ID
	sq := Select("COUNT(*) as count").
		From("scrobbles s").
		Join("media_file mf ON s.media_file_id = mf.id").
		Where(Eq{"s.user_id": userID}).
		Where("s.submission_time >= ?", from.Unix()).
		Where("s.submission_time < ?", to.Unix())

	if len(options) > 0 && options[0].Filters != nil {
		sq = sq.Where(options[0].Filters)
	}

	var res struct{ Count int64 }
	err := r.queryOne(sq, &res)
	return res.Count, err
}

func (r *scrobbleRepository) GetTotalByArtist(from, to time.Time, options ...model.QueryOptions) (model.ScrobbleTotals, error) {
	userID := loggedUser(r.ctx).ID
	sq := Select(
		"a.id",
		"a.name",
		"COUNT(*) as play_count",
		"MAX(s.submission_time) * 1000 as latest_scrobble_at",
	).
		From("scrobbles s").
		Join("media_file mf ON s.media_file_id = mf.id").
		Join("artist a ON mf.artist_id = a.id").
		Where(Eq{"s.user_id": userID}).
		Where("s.submission_time >= ?", from.Unix()).
		Where("s.submission_time < ?", to.Unix()).
		GroupBy("a.id", "a.name").
		OrderBy("play_count DESC", "latest_scrobble_at DESC")

	if len(options) > 0 {
		if options[0].Max > 0 {
			sq = sq.Limit(uint64(options[0].Max))
		}
		if options[0].Offset > 0 {
			sq = sq.Offset(uint64(options[0].Offset))
		}
	}

	var results model.ScrobbleTotals
	err := r.queryAll(sq, &results)
	return results, err
}

func (r *scrobbleRepository) GetTotalByAlbum(from, to time.Time, options ...model.QueryOptions) (model.ScrobbleTotals, error) {
	userID := loggedUser(r.ctx).ID
	sq := Select(
		"al.id",
		"al.name",
		"COUNT(*) as play_count",
		"MAX(s.submission_time) * 1000 as latest_scrobble_at",
		"al.album_artist_id as artist_id",
		"al.album_artist as artist_name",
	).
		From("scrobbles s").
		Join("media_file mf ON s.media_file_id = mf.id").
		Join("album al ON mf.album_id = al.id").
		Where(Eq{"s.user_id": userID}).
		Where("s.submission_time >= ?", from.Unix()).
		Where("s.submission_time < ?", to.Unix()).
		GroupBy("al.id", "al.name", "al.album_artist_id", "al.album_artist").
		OrderBy("play_count DESC", "latest_scrobble_at DESC")

	if len(options) > 0 {
		if options[0].Max > 0 {
			sq = sq.Limit(uint64(options[0].Max))
		}
		if options[0].Offset > 0 {
			sq = sq.Offset(uint64(options[0].Offset))
		}
	}

	var results model.ScrobbleTotals
	err := r.queryAll(sq, &results)
	return results, err
}

func (r *scrobbleRepository) GetTotalBySong(from, to time.Time, options ...model.QueryOptions) (model.ScrobbleTotals, error) {
	userID := loggedUser(r.ctx).ID
	sq := Select(
		"mf.id",
		"mf.title as name",
		"COUNT(*) as play_count",
		"MAX(s.submission_time) * 1000 as latest_scrobble_at",
		"mf.album_id",
		"mf.album as album_name",
		"mf.artist_id",
		"mf.artist as artist_name",
	).
		From("scrobbles s").
		Join("media_file mf ON s.media_file_id = mf.id").
		Where(Eq{"s.user_id": userID}).
		Where("s.submission_time >= ?", from.Unix()).
		Where("s.submission_time < ?", to.Unix()).
		GroupBy("mf.id", "mf.title", "mf.album_id", "mf.album", "mf.artist_id", "mf.artist").
		OrderBy("play_count DESC", "latest_scrobble_at DESC")

	if len(options) > 0 {
		if options[0].Max > 0 {
			sq = sq.Limit(uint64(options[0].Max))
		}
		if options[0].Offset > 0 {
			sq = sq.Offset(uint64(options[0].Offset))
		}
	}

	var results model.ScrobbleTotals
	err := r.queryAll(sq, &results)
	return results, err
}
