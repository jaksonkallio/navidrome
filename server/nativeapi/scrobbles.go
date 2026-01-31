package nativeapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/go-chi/chi/v5"
	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/utils/req"
)

func (api *Router) addScrobbleHistoryRoute(r chi.Router) {
	r.Route("/scrobbles", func(r chi.Router) {
		r.Get("/", getScrobbleHistory(api.ds))
		r.Route("/total", func(r chi.Router) {
			r.Get("/artist", getScrobbleTotalByArtist(api.ds))
			r.Get("/album", getScrobbleTotalByAlbum(api.ds))
			r.Get("/song", getScrobbleTotalBySong(api.ds))
		})
	})
}

// parseTimeRange extracts from/to time range from request, defaulting to all time
func parseTimeRange(r *http.Request) (from, to time.Time) {
	p := req.Params(r)
	now := time.Now()
	from = p.TimeOr("from", time.UnixMilli(0))
	to = p.TimeOr("to", now)
	return from, to
}

// parsePagination extracts react-admin compatible pagination parameters
func parsePagination(r *http.Request) (offset, limit int) {
	p := req.Params(r)
	start := p.IntOr("_start", 0)
	end := p.IntOr("_end", 0)

	if end > start {
		return start, end - start
	}
	return 0, 0
}

// parseSort extracts react-admin compatible sort parameters
func parseSort(r *http.Request) (sort, order string) {
	p := req.Params(r)
	sort = p.StringOr("_sort", "")
	order = p.StringOr("_order", "")
	return sort, order
}

// parseFilters extracts optional media_file_id/artist_id/album_id filters
func parseFilters(r *http.Request) squirrel.Sqlizer {
	p := req.Params(r)
	var conditions []squirrel.Sqlizer

	if artistID, err := p.String("artist_id"); err == nil && artistID != "" {
		conditions = append(conditions, squirrel.Eq{"mf.artist_id": artistID})
	}
	if albumID, err := p.String("album_id"); err == nil && albumID != "" {
		conditions = append(conditions, squirrel.Eq{"mf.album_id": albumID})
	}
	if mediaFileID, err := p.String("media_file_id"); err == nil && mediaFileID != "" {
		conditions = append(conditions, squirrel.Eq{"s.media_file_id": mediaFileID})
	}

	if len(conditions) == 0 {
		return nil
	}
	if len(conditions) == 1 {
		return conditions[0]
	}
	return squirrel.And(conditions)
}

func getScrobbleHistory(ds model.DataStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		from, to := parseTimeRange(r)
		offset, limit := parsePagination(r)
		sort, order := parseSort(r)
		filters := parseFilters(r)

		options := model.QueryOptions{
			Sort:    sort,
			Order:   order,
			Offset:  offset,
			Max:     limit,
			Filters: filters,
		}

		repo := ds.Scrobble(ctx)

		total, err := repo.CountHistory(from, to, options)
		if err != nil {
			log.Error(ctx, "Error counting scrobble history", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		history, err := repo.GetHistory(from, to, options)
		if err != nil {
			log.Error(ctx, "Error retrieving scrobble history", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		resp, err := json.Marshal(history)
		if err != nil {
			log.Error(ctx, "Error marshalling scrobble history", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Total-Count", strconv.FormatInt(total, 10))
		_, _ = w.Write(resp)
	}
}

func getScrobbleTotalByArtist(ds model.DataStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		from, to := parseTimeRange(r)
		offset, limit := parsePagination(r)

		options := model.QueryOptions{
			Offset: offset,
			Max:    limit,
		}

		totals, err := ds.Scrobble(ctx).GetTotalByArtist(from, to, options)
		if err != nil {
			log.Error(ctx, "Error retrieving scrobble totals by artist", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		resp, err := json.Marshal(totals)
		if err != nil {
			log.Error(ctx, "Error marshalling scrobble totals", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(resp)
	}
}

func getScrobbleTotalByAlbum(ds model.DataStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		from, to := parseTimeRange(r)
		offset, limit := parsePagination(r)

		options := model.QueryOptions{
			Offset: offset,
			Max:    limit,
		}

		totals, err := ds.Scrobble(ctx).GetTotalByAlbum(from, to, options)
		if err != nil {
			log.Error(ctx, "Error retrieving scrobble totals by album", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		resp, err := json.Marshal(totals)
		if err != nil {
			log.Error(ctx, "Error marshalling scrobble totals", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(resp)
	}
}

func getScrobbleTotalBySong(ds model.DataStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		from, to := parseTimeRange(r)
		offset, limit := parsePagination(r)

		options := model.QueryOptions{
			Offset: offset,
			Max:    limit,
		}

		totals, err := ds.Scrobble(ctx).GetTotalBySong(from, to, options)
		if err != nil {
			log.Error(ctx, "Error retrieving scrobble totals by song", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		resp, err := json.Marshal(totals)
		if err != nil {
			log.Error(ctx, "Error marshalling scrobble totals", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(resp)
	}
}
