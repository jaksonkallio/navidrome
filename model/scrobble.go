package model

import "time"

type Scrobble struct {
	MediaFileID    string
	UserID         string
	SubmissionTime time.Time
}

// ScrobbleHistoryEntry represents a scrobble with basic media file details
type ScrobbleHistoryEntry struct {
	MediaFileID    string    `json:"mediaFileId" db:"media_file_id"`
	SubmissionTime time.Time `json:"submissionTime" db:"submission_time"`
	Title          string    `json:"title" db:"title"`
	Album          string    `json:"album" db:"album"`
	Artist         string    `json:"artist" db:"artist"`
	AlbumID        string    `json:"albumId" db:"album_id"`
	ArtistID       string    `json:"artistId" db:"artist_id"`
	Duration       float32   `json:"duration" db:"duration"`
}

type ScrobbleHistory []ScrobbleHistoryEntry

// ScrobbleTotal represents aggregated play counts by artist, album, or song dimension
type ScrobbleTotal struct {
	ID               string `json:"id" db:"id"`
	Name             string `json:"name" db:"name"`
	PlayCount        int64  `json:"playCount" db:"play_count"`
	LatestScrobbleAt int64  `json:"latestScrobbleAt" db:"latest_scrobble_at"`
	AlbumID          string `json:"albumId,omitempty" db:"album_id"`
	AlbumName        string `json:"albumName,omitempty" db:"album_name"`
	ArtistID         string `json:"artistId,omitempty" db:"artist_id"`
	ArtistName       string `json:"artistName,omitempty" db:"artist_name"`
}

type ScrobbleTotals []ScrobbleTotal

type ScrobbleRepository interface {
	RecordScrobble(mediaFileID string, submissionTime time.Time) error

	// Scrobble history retrieval methods
	GetHistory(from, to time.Time, options ...QueryOptions) (ScrobbleHistory, error)
	CountHistory(from, to time.Time, options ...QueryOptions) (int64, error)

	// Aggregation by dimension
	GetTotalByArtist(from, to time.Time, options ...QueryOptions) (ScrobbleTotals, error)
	GetTotalByAlbum(from, to time.Time, options ...QueryOptions) (ScrobbleTotals, error)
	GetTotalBySong(from, to time.Time, options ...QueryOptions) (ScrobbleTotals, error)
}
