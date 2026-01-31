package nativeapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/tests"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Scrobbles Endpoints", func() {
	var (
		ds           *tests.MockDataStore
		scrobbleRepo *tests.MockScrobbleRepo
		user         model.User
		userRepo     *tests.MockedUserRepo
	)

	BeforeEach(func() {
		scrobbleRepo = &tests.MockScrobbleRepo{}
		user = model.User{ID: "u1", UserName: "user"}
		userRepo = tests.CreateMockUserRepo()
		_ = userRepo.Put(&user)
		ds = &tests.MockDataStore{
			MockedScrobble: scrobbleRepo,
			MockedUser:     userRepo,
			MockedProperty: &tests.MockedPropertyRepo{},
		}
	})

	Describe("GET /scrobbles", func() {
		It("returns scrobble history", func() {
			scrobbleRepo.History = model.ScrobbleHistory{
				{MediaFileID: "mf1", Title: "Song 1", Artist: "Artist 1", SubmissionTime: time.Now()},
				{MediaFileID: "mf2", Title: "Song 2", Artist: "Artist 2", SubmissionTime: time.Now()},
			}
			scrobbleRepo.HistoryCount = 2

			req := httptest.NewRequest("GET", "/scrobbles", nil)
			req = req.WithContext(request.WithUser(req.Context(), user))
			w := httptest.NewRecorder()

			getScrobbleHistory(ds)(w, req)
			Expect(w.Code).To(Equal(http.StatusOK))
			Expect(w.Header().Get("Content-Type")).To(Equal("application/json"))
			Expect(w.Header().Get("X-Total-Count")).To(Equal("2"))

			var resp model.ScrobbleHistory
			Expect(json.Unmarshal(w.Body.Bytes(), &resp)).To(Succeed())
			Expect(resp).To(HaveLen(2))
		})

		It("returns empty array when no scrobbles", func() {
			scrobbleRepo.History = model.ScrobbleHistory{}
			scrobbleRepo.HistoryCount = 0

			req := httptest.NewRequest("GET", "/scrobbles", nil)
			req = req.WithContext(request.WithUser(req.Context(), user))
			w := httptest.NewRecorder()

			getScrobbleHistory(ds)(w, req)
			Expect(w.Code).To(Equal(http.StatusOK))
			Expect(w.Header().Get("X-Total-Count")).To(Equal("0"))
		})

		It("returns internal server error on repository error", func() {
			scrobbleRepo.Err = model.ErrNotFound

			req := httptest.NewRequest("GET", "/scrobbles", nil)
			req = req.WithContext(request.WithUser(req.Context(), user))
			w := httptest.NewRecorder()

			getScrobbleHistory(ds)(w, req)
			Expect(w.Code).To(Equal(http.StatusInternalServerError))
		})
	})

	Describe("GET /scrobbles/total/artist", func() {
		It("returns totals by artist", func() {
			scrobbleRepo.TotalsByArtist = model.ScrobbleTotals{
				{ID: "ar1", Name: "Artist 1", PlayCount: 10},
				{ID: "ar2", Name: "Artist 2", PlayCount: 5},
			}

			req := httptest.NewRequest("GET", "/scrobbles/total/artist", nil)
			req = req.WithContext(request.WithUser(req.Context(), user))
			w := httptest.NewRecorder()

			getScrobbleTotalByArtist(ds)(w, req)
			Expect(w.Code).To(Equal(http.StatusOK))
			Expect(w.Header().Get("Content-Type")).To(Equal("application/json"))

			var resp model.ScrobbleTotals
			Expect(json.Unmarshal(w.Body.Bytes(), &resp)).To(Succeed())
			Expect(resp).To(HaveLen(2))
			Expect(resp[0].Name).To(Equal("Artist 1"))
			Expect(resp[0].PlayCount).To(Equal(int64(10)))
		})

		It("returns internal server error on repository error", func() {
			scrobbleRepo.Err = model.ErrNotFound

			req := httptest.NewRequest("GET", "/scrobbles/total/artist", nil)
			req = req.WithContext(request.WithUser(req.Context(), user))
			w := httptest.NewRecorder()

			getScrobbleTotalByArtist(ds)(w, req)
			Expect(w.Code).To(Equal(http.StatusInternalServerError))
		})
	})

	Describe("GET /scrobbles/total/album", func() {
		It("returns totals by album", func() {
			scrobbleRepo.TotalsByAlbum = model.ScrobbleTotals{
				{ID: "al1", Name: "Album 1", PlayCount: 15, ArtistID: "ar1"},
			}

			req := httptest.NewRequest("GET", "/scrobbles/total/album", nil)
			req = req.WithContext(request.WithUser(req.Context(), user))
			w := httptest.NewRecorder()

			getScrobbleTotalByAlbum(ds)(w, req)
			Expect(w.Code).To(Equal(http.StatusOK))

			var resp model.ScrobbleTotals
			Expect(json.Unmarshal(w.Body.Bytes(), &resp)).To(Succeed())
			Expect(resp).To(HaveLen(1))
			Expect(resp[0].Name).To(Equal("Album 1"))
		})
	})

	Describe("GET /scrobbles/total/song", func() {
		It("returns totals by song", func() {
			scrobbleRepo.TotalsBySong = model.ScrobbleTotals{
				{ID: "mf1", Name: "Song 1", PlayCount: 20, AlbumID: "al1", ArtistID: "ar1"},
			}

			req := httptest.NewRequest("GET", "/scrobbles/total/song", nil)
			req = req.WithContext(request.WithUser(req.Context(), user))
			w := httptest.NewRecorder()

			getScrobbleTotalBySong(ds)(w, req)
			Expect(w.Code).To(Equal(http.StatusOK))

			var resp model.ScrobbleTotals
			Expect(json.Unmarshal(w.Body.Bytes(), &resp)).To(Succeed())
			Expect(resp).To(HaveLen(1))
			Expect(resp[0].Name).To(Equal("Song 1"))
		})
	})

	Describe("Query parameter parsing", func() {
		It("handles custom time range", func() {
			scrobbleRepo.History = model.ScrobbleHistory{}
			scrobbleRepo.HistoryCount = 0

			// from=0 means Unix epoch
			req := httptest.NewRequest("GET", "/scrobbles?from=0&to=1704067200000", nil)
			req = req.WithContext(request.WithUser(req.Context(), user))
			w := httptest.NewRecorder()

			getScrobbleHistory(ds)(w, req)
			Expect(w.Code).To(Equal(http.StatusOK))
		})

		It("handles pagination parameters", func() {
			scrobbleRepo.History = model.ScrobbleHistory{}
			scrobbleRepo.HistoryCount = 100

			req := httptest.NewRequest("GET", "/scrobbles?_start=10&_end=20", nil)
			req = req.WithContext(request.WithUser(req.Context(), user))
			w := httptest.NewRecorder()

			getScrobbleHistory(ds)(w, req)
			Expect(w.Code).To(Equal(http.StatusOK))
		})

		It("handles media_file_id filter", func() {
			scrobbleRepo.History = model.ScrobbleHistory{}
			scrobbleRepo.HistoryCount = 0

			req := httptest.NewRequest("GET", "/scrobbles?media_file_id=mf123", nil)
			req = req.WithContext(request.WithUser(req.Context(), user))
			w := httptest.NewRecorder()

			getScrobbleHistory(ds)(w, req)
			Expect(w.Code).To(Equal(http.StatusOK))
		})

		It("handles artist_id filter", func() {
			scrobbleRepo.History = model.ScrobbleHistory{}
			scrobbleRepo.HistoryCount = 0

			req := httptest.NewRequest("GET", "/scrobbles?artist_id=ar123", nil)
			req = req.WithContext(request.WithUser(req.Context(), user))
			w := httptest.NewRecorder()

			getScrobbleHistory(ds)(w, req)
			Expect(w.Code).To(Equal(http.StatusOK))
		})

		It("handles album_id filter", func() {
			scrobbleRepo.History = model.ScrobbleHistory{}
			scrobbleRepo.HistoryCount = 0

			req := httptest.NewRequest("GET", "/scrobbles?album_id=al123", nil)
			req = req.WithContext(request.WithUser(req.Context(), user))
			w := httptest.NewRecorder()

			getScrobbleHistory(ds)(w, req)
			Expect(w.Code).To(Equal(http.StatusOK))
		})
	})
})
