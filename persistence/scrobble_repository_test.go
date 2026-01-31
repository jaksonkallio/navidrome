package persistence

import (
	"context"
	"time"

	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/id"
	"github.com/navidrome/navidrome/model/request"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/pocketbase/dbx"
)

var _ = Describe("ScrobbleRepository", func() {
	var repo model.ScrobbleRepository
	var rawRepo sqlRepository
	var ctx context.Context
	var fileID string
	var userID string

	BeforeEach(func() {
		fileID = id.NewRandom()
		userID = id.NewRandom()
		ctx = request.WithUser(log.NewContext(GinkgoT().Context()), model.User{ID: userID, UserName: "johndoe", IsAdmin: true})
		db := GetDBXBuilder()
		repo = NewScrobbleRepository(ctx, db)

		rawRepo = sqlRepository{
			ctx:       ctx,
			tableName: "scrobbles",
			db:        db,
		}
	})

	AfterEach(func() {
		_, _ = rawRepo.db.Delete("scrobbles", dbx.HashExp{"media_file_id": fileID}).Execute()
		_, _ = rawRepo.db.Delete("media_file", dbx.HashExp{"id": fileID}).Execute()
		_, _ = rawRepo.db.Delete("user", dbx.HashExp{"id": userID}).Execute()
	})

	Describe("RecordScrobble", func() {
		It("records a scrobble event", func() {
			submissionTime := time.Now().UTC()

			// Insert User
			_, err := rawRepo.db.Insert("user", dbx.Params{
				"id":         userID,
				"user_name":  "user",
				"password":   "pw",
				"created_at": time.Now(),
				"updated_at": time.Now(),
			}).Execute()
			Expect(err).ToNot(HaveOccurred())

			// Insert MediaFile
			_, err = rawRepo.db.Insert("media_file", dbx.Params{
				"id":         fileID,
				"path":       "path",
				"created_at": time.Now(),
				"updated_at": time.Now(),
			}).Execute()
			Expect(err).ToNot(HaveOccurred())

			err = repo.RecordScrobble(fileID, submissionTime)
			Expect(err).ToNot(HaveOccurred())

			// Verify insertion
			var scrobble struct {
				MediaFileID    string `db:"media_file_id"`
				UserID         string `db:"user_id"`
				SubmissionTime int64  `db:"submission_time"`
			}
			err = rawRepo.db.Select("*").From("scrobbles").
				Where(dbx.HashExp{"media_file_id": fileID, "user_id": userID}).
				One(&scrobble)
			Expect(err).ToNot(HaveOccurred())
			Expect(scrobble.MediaFileID).To(Equal(fileID))
			Expect(scrobble.UserID).To(Equal(userID))
			Expect(scrobble.SubmissionTime).To(Equal(submissionTime.Unix()))
		})
	})

	Describe("History Methods", func() {
		var otherUserID string
		var fileID2, fileID3 string
		var artistID, albumID string
		var baseTime time.Time

		BeforeEach(func() {
			otherUserID = id.NewRandom()
			fileID2 = id.NewRandom()
			fileID3 = id.NewRandom()
			artistID = id.NewRandom()
			albumID = id.NewRandom()
			baseTime = time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC)

			// Insert Users with unique usernames based on IDs
			_, err := rawRepo.db.Insert("user", dbx.Params{
				"id":         userID,
				"user_name":  "testuser_" + userID[:8],
				"password":   "pw",
				"created_at": time.Now(),
				"updated_at": time.Now(),
			}).Execute()
			Expect(err).ToNot(HaveOccurred())

			_, err = rawRepo.db.Insert("user", dbx.Params{
				"id":         otherUserID,
				"user_name":  "otheruser_" + otherUserID[:8],
				"password":   "pw",
				"created_at": time.Now(),
				"updated_at": time.Now(),
			}).Execute()
			Expect(err).ToNot(HaveOccurred())

			// Insert Artist
			_, err = rawRepo.db.Insert("artist", dbx.Params{
				"id":   artistID,
				"name": "Test Artist",
			}).Execute()
			Expect(err).ToNot(HaveOccurred())

			// Insert Album
			_, err = rawRepo.db.Insert("album", dbx.Params{
				"id":              albumID,
				"name":            "Test Album",
				"album_artist_id": artistID,
			}).Execute()
			Expect(err).ToNot(HaveOccurred())

			// Insert MediaFiles
			for i, fid := range []string{fileID, fileID2, fileID3} {
				_, err = rawRepo.db.Insert("media_file", dbx.Params{
					"id":         fid,
					"path":       "path" + string(rune('1'+i)),
					"title":      "Song " + string(rune('A'+i)),
					"album":      "Test Album",
					"artist":     "Test Artist",
					"album_id":   albumID,
					"artist_id":  artistID,
					"duration":   180.0 + float32(i*10),
					"created_at": time.Now(),
					"updated_at": time.Now(),
				}).Execute()
				Expect(err).ToNot(HaveOccurred())
			}

			// Insert scrobbles for current user
			// Day 1: 3 plays of fileID
			for i := 0; i < 3; i++ {
				_, err = rawRepo.db.Insert("scrobbles", dbx.Params{
					"media_file_id":   fileID,
					"user_id":         userID,
					"submission_time": baseTime.Add(time.Duration(i) * time.Hour).Unix(),
				}).Execute()
				Expect(err).ToNot(HaveOccurred())
			}

			// Day 1: 2 plays of fileID2
			for i := 0; i < 2; i++ {
				_, err = rawRepo.db.Insert("scrobbles", dbx.Params{
					"media_file_id":   fileID2,
					"user_id":         userID,
					"submission_time": baseTime.Add(time.Duration(3+i) * time.Hour).Unix(),
				}).Execute()
				Expect(err).ToNot(HaveOccurred())
			}

			// Day 2: 1 play of fileID3
			_, err = rawRepo.db.Insert("scrobbles", dbx.Params{
				"media_file_id":   fileID3,
				"user_id":         userID,
				"submission_time": baseTime.Add(24 * time.Hour).Unix(),
			}).Execute()
			Expect(err).ToNot(HaveOccurred())

			// Scrobbles for other user (should not be visible)
			_, err = rawRepo.db.Insert("scrobbles", dbx.Params{
				"media_file_id":   fileID,
				"user_id":         otherUserID,
				"submission_time": baseTime.Unix(),
			}).Execute()
			Expect(err).ToNot(HaveOccurred())
		})

		AfterEach(func() {
			_, _ = rawRepo.db.Delete("scrobbles", dbx.HashExp{"user_id": userID}).Execute()
			_, _ = rawRepo.db.Delete("scrobbles", dbx.HashExp{"user_id": otherUserID}).Execute()
			_, _ = rawRepo.db.Delete("media_file", dbx.HashExp{"id": fileID2}).Execute()
			_, _ = rawRepo.db.Delete("media_file", dbx.HashExp{"id": fileID3}).Execute()
			_, _ = rawRepo.db.Delete("album", dbx.HashExp{"id": albumID}).Execute()
			_, _ = rawRepo.db.Delete("artist", dbx.HashExp{"id": artistID}).Execute()
			_, _ = rawRepo.db.Delete("user", dbx.HashExp{"id": otherUserID}).Execute()
		})

		Describe("GetHistory", func() {
			It("returns scrobble history for the current user only", func() {
				from := baseTime.Add(-time.Hour)
				to := baseTime.Add(48 * time.Hour)

				history, err := repo.GetHistory(from, to)
				Expect(err).ToNot(HaveOccurred())
				Expect(history).To(HaveLen(6)) // Only current user's scrobbles
			})

			It("filters by time range", func() {
				from := baseTime.Add(-time.Hour)
				to := baseTime.Add(6 * time.Hour)

				history, err := repo.GetHistory(from, to)
				Expect(err).ToNot(HaveOccurred())
				Expect(history).To(HaveLen(5)) // Day 1 scrobbles only
			})

			It("supports pagination", func() {
				from := baseTime.Add(-time.Hour)
				to := baseTime.Add(48 * time.Hour)

				options := model.QueryOptions{
					Max:    2,
					Offset: 0,
				}
				history, err := repo.GetHistory(from, to, options)
				Expect(err).ToNot(HaveOccurred())
				Expect(history).To(HaveLen(2))
			})

			It("returns correct media file details", func() {
				from := baseTime.Add(-time.Hour)
				to := baseTime.Add(30 * time.Minute) // Only include the first scrobble at baseTime

				history, err := repo.GetHistory(from, to)
				Expect(err).ToNot(HaveOccurred())
				Expect(history).To(HaveLen(1))
				Expect(history[0].Title).To(Equal("Song A"))
				Expect(history[0].Album).To(Equal("Test Album"))
				Expect(history[0].Artist).To(Equal("Test Artist"))
			})
		})

		Describe("CountHistory", func() {
			It("returns the total count for the current user", func() {
				from := baseTime.Add(-time.Hour)
				to := baseTime.Add(48 * time.Hour)

				count, err := repo.CountHistory(from, to)
				Expect(err).ToNot(HaveOccurred())
				Expect(count).To(Equal(int64(6)))
			})

			It("filters by time range", func() {
				from := baseTime.Add(-time.Hour)
				to := baseTime.Add(6 * time.Hour)

				count, err := repo.CountHistory(from, to)
				Expect(err).ToNot(HaveOccurred())
				Expect(count).To(Equal(int64(5)))
			})
		})

		Describe("GetTotalByArtist", func() {
			It("returns aggregated counts by artist", func() {
				from := baseTime.Add(-time.Hour)
				to := baseTime.Add(48 * time.Hour)

				totals, err := repo.GetTotalByArtist(from, to)
				Expect(err).ToNot(HaveOccurred())
				Expect(totals).To(HaveLen(1))
				Expect(totals[0].Name).To(Equal("Test Artist"))
				Expect(totals[0].PlayCount).To(Equal(int64(6)))
			})
		})

		Describe("GetTotalByAlbum", func() {
			It("returns aggregated counts by album", func() {
				from := baseTime.Add(-time.Hour)
				to := baseTime.Add(48 * time.Hour)

				totals, err := repo.GetTotalByAlbum(from, to)
				Expect(err).ToNot(HaveOccurred())
				Expect(totals).To(HaveLen(1))
				Expect(totals[0].Name).To(Equal("Test Album"))
				Expect(totals[0].PlayCount).To(Equal(int64(6)))
			})
		})

		Describe("GetTotalBySong", func() {
			It("returns aggregated counts by song", func() {
				from := baseTime.Add(-time.Hour)
				to := baseTime.Add(48 * time.Hour)

				totals, err := repo.GetTotalBySong(from, to)
				Expect(err).ToNot(HaveOccurred())
				Expect(totals).To(HaveLen(3))
				// Should be ordered by play_count DESC
				Expect(totals[0].Name).To(Equal("Song A"))
				Expect(totals[0].PlayCount).To(Equal(int64(3)))
				Expect(totals[1].Name).To(Equal("Song B"))
				Expect(totals[1].PlayCount).To(Equal(int64(2)))
				Expect(totals[2].Name).To(Equal("Song C"))
				Expect(totals[2].PlayCount).To(Equal(int64(1)))
			})
		})

	})
})
