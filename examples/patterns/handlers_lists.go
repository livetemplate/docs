package patterns

import (
	"cmp"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/livetemplate/livetemplate"
)

// listPageSize is the page size used by Click To Load (#9) and Infinite Scroll (#10).
const listPageSize = 10

// --- Pattern #8: Delete Row ---

// >>> region:delete-row
// DeleteRowController holds a shared in-memory "database" protected by a
// mutex. Mount copies the DB snapshot into per-session state on every
// connect, so deletions persist across reloads and cross-handler navigation
// without needing `lvt:"persist"` struct tags. The DB lives for the life
// of the process; restarting the server resets it.
type DeleteRowController struct {
	mu    sync.Mutex
	items []Item
}

const deleteRowInitialCount = 5

func newDeleteRowController() *DeleteRowController {
	return &DeleteRowController{items: getItemPage(1, deleteRowInitialCount)}
}

// snapshot returns an independent copy of the current DB. Caller must not
// hold c.mu when invoking (this method acquires it internally).
func (c *DeleteRowController) snapshot() []Item {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.items)
}

func (c *DeleteRowController) Mount(state DeleteRowState, ctx *livetemplate.Context) (DeleteRowState, error) {
	state.Items = c.snapshot()
	return state, nil
}

func (c *DeleteRowController) Delete(state DeleteRowState, ctx *livetemplate.Context) (DeleteRowState, error) {
	// Button sends its `value` attribute as data.value — see
	// docs/references/progressive-complexity-reference.md.
	id := ctx.GetString("value")
	c.mu.Lock()
	c.items = slices.DeleteFunc(c.items, func(item Item) bool {
		return item.ID == id
	})
	c.mu.Unlock()
	state.Items = c.snapshot()
	return state, nil
}

// Restore refills the DB to its initial state. Wired to a button that
// appears after the last item is deleted, so visitors can reset the demo
// without restarting the server.
func (c *DeleteRowController) Restore(state DeleteRowState, ctx *livetemplate.Context) (DeleteRowState, error) {
	c.mu.Lock()
	c.items = getItemPage(1, deleteRowInitialCount)
	c.mu.Unlock()
	state.Items = c.snapshot()
	return state, nil
}

func deleteRowHandler() http.Handler {
	tmpl := newLayoutTmpl("templates/layout.tmpl", "templates/lists/delete-row.tmpl")
	return tmpl.Handle(newDeleteRowController(), livetemplate.AsState(&DeleteRowState{
		Title:    "Delete Row",
		Category: "Lists & Data",
	}))
}

// <<< region:delete-row

// --- Pattern #9: Click To Load ---

// >>> region:click-to-load
type ClickToLoadController struct{}

func (c *ClickToLoadController) LoadMore(state ClickToLoadState, ctx *livetemplate.Context) (ClickToLoadState, error) {
	state.CurrentPage++
	newItems := getItemPage(state.CurrentPage, listPageSize)
	state.Items = append(state.Items, newItems...)
	state.HasMore = len(newItems) == listPageSize
	return state, nil
}

func clickToLoadHandler() http.Handler {
	tmpl := newLayoutTmpl("templates/layout.tmpl", "templates/lists/click-to-load.tmpl")
	return tmpl.Handle(&ClickToLoadController{}, livetemplate.AsState(&ClickToLoadState{
		Title:       "Click To Load",
		Category:    "Lists & Data",
		Items:       getItemPage(1, listPageSize),
		CurrentPage: 1,
		HasMore:     true,
	}))
}

// <<< region:click-to-load

// --- Pattern #11: Value Select (Cascading Selects) ---

// >>> region:value-select
type ValueSelectController struct{}

func (c *ValueSelectController) Mount(state ValueSelectState, ctx *livetemplate.Context) (ValueSelectState, error) {
	state.Makes = getCarMakes()
	if state.Make != "" {
		state.Models = getCarModels(state.Make)
	}
	return state, nil
}

func (c *ValueSelectController) Change(state ValueSelectState, ctx *livetemplate.Context) (ValueSelectState, error) {
	if ctx.Has("make") {
		state.Make = ctx.GetString("make")
		state.Models = getCarModels(state.Make)
		// Auto-select first model so the user sees the cascade propagate.
		state.Model = ""
		if len(state.Models) > 0 {
			state.Model = state.Models[0]
		}
	}
	if ctx.Has("model") {
		state.Model = ctx.GetString("model")
	}
	return state, nil
}

func valueSelectHandler() http.Handler {
	tmpl := newLayoutTmpl("templates/layout.tmpl", "templates/lists/value-select.tmpl")
	return tmpl.Handle(&ValueSelectController{}, livetemplate.AsState(&ValueSelectState{
		Title:    "Value Select",
		Category: "Lists & Data",
	}))
}

// <<< region:value-select

// --- Pattern #10: Infinite Scroll ---

// >>> region:infinite-scroll
type InfiniteScrollController struct{}

// LoadMore is dispatched by the client-side IntersectionObserver when
// <div lvt-scroll-sentinel> becomes visible. Uses the larger
// infiniteScrollDataset (100 items) so the auto-pagination cascade is
// actually visible during the demo; ClickToLoad uses the 25-item
// listDataset which only needs a couple of clicks.
func (c *InfiniteScrollController) LoadMore(state InfiniteScrollState, ctx *livetemplate.Context) (InfiniteScrollState, error) {
	state.CurrentPage++
	newItems := getInfiniteScrollPage(state.CurrentPage, listPageSize)
	state.Items = append(state.Items, newItems...)
	state.HasMore = len(newItems) == listPageSize
	return state, nil
}

func infiniteScrollHandler() http.Handler {
	tmpl := newLayoutTmpl("templates/layout.tmpl", "templates/lists/infinite-scroll.tmpl")
	return tmpl.Handle(&InfiniteScrollController{}, livetemplate.AsState(&InfiniteScrollState{
		Title:       "Infinite Scroll",
		Category:    "Lists & Data",
		Items:       getInfiniteScrollPage(1, listPageSize),
		CurrentPage: 1,
		HasMore:     true,
	}))
}

// <<< region:infinite-scroll

// --- Sortable List ---

// >>> region:sortable
// SortableController holds the list ordering process-wide so it persists across reloads (live multi-tab sync would need Publish to SelfTopic()).
type SortableController struct {
	mu    sync.Mutex
	items []SortableItem
}

func newSortableController() *SortableController {
	return &SortableController{items: initialSortableItems()}
}

func (c *SortableController) snapshot() []SortableItem {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.items)
}

func (c *SortableController) Mount(state SortableState, ctx *livetemplate.Context) (SortableState, error) {
	state.Items = c.snapshot()
	return state, nil
}

// Reorder reads dragSourceKey / dragTargetKey (injected by livetemplate/client from the source/target data-key) and always repopulates state.Items from the locked snapshot — the framework-provided value is per-session and may lag the shared ordering.
func (c *SortableController) Reorder(state SortableState, ctx *livetemplate.Context) (SortableState, error) {
	src := ctx.GetString("dragSourceKey")
	tgt := ctx.GetString("dragTargetKey")

	c.mu.Lock()
	defer c.mu.Unlock()

	if src == "" || tgt == "" || src == tgt {
		state.Items = slices.Clone(c.items)
		return state, nil
	}

	srcIdx, tgtIdx := -1, -1
	for i, it := range c.items {
		if it.Key == src {
			srcIdx = i
		}
		if it.Key == tgt {
			tgtIdx = i
		}
		if srcIdx >= 0 && tgtIdx >= 0 {
			break
		}
	}
	if srcIdx < 0 || tgtIdx < 0 {
		state.Items = slices.Clone(c.items)
		return state, nil
	}

	moved := c.items[srcIdx]
	c.items = slices.Delete(c.items, srcIdx, srcIdx+1)
	if srcIdx < tgtIdx {
		tgtIdx--
	}
	c.items = slices.Insert(c.items, tgtIdx, moved)

	state.Items = slices.Clone(c.items)
	return state, nil
}

func (c *SortableController) Reset(state SortableState, ctx *livetemplate.Context) (SortableState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = initialSortableItems()
	state.Items = slices.Clone(c.items)
	return state, nil
}

func sortableHandler() http.Handler {
	tmpl := newLayoutTmpl("templates/layout.tmpl", "templates/lists/sortable.tmpl")
	return tmpl.Handle(newSortableController(), livetemplate.AsState(&SortableState{
		Title:    "Sortable List",
		Category: "Lists & Data",
	}))
}

// <<< region:sortable

// --- Large Table (10k-row streaming-range demo) ---

// >>> region:large-table
const (
	largeTableSortByName   = "name"
	largeTableSortByEmail  = "email"
	largeTableSortByStatus = "status"
	largeTableSortByScore  = "score"
	largeTableSortAsc      = "asc"
	largeTableSortDesc     = "desc"
	largeTableAppendBatch  = 50
	largeTablePage         = 100
	largeTablePushCap      = 500
	largeTablePushDelay    = 100 * time.Millisecond
)

// LargeTableController owns the row dataset process-wide. Mu protects
// rows + nextID + rng. Filter/sort live per-session in LargeTableState.
// SeedSize is captured at construction so Reset returns to the same N
// even when overridden via LARGE_TABLE_SIZE.
type LargeTableController struct {
	mu       sync.Mutex
	rows     []LargeRow
	nextID   int
	seedSize int
	rng      *rand.Rand
}

func newLargeTableController() *LargeTableController {
	size := largeTableDefaultSize
	if v := os.Getenv("LARGE_TABLE_SIZE"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			size = n
		}
	}
	return &LargeTableController{
		rows:     largeTableSeed(size),
		nextID:   size + 1,
		seedSize: size,
		rng:      rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (c *LargeTableController) snapshot() []LargeRow {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.rows)
}

// applyView is pure: filters + sorts the snapshot per session settings
// and returns the displayed slice. No controller mutation.
func (c *LargeTableController) applyView(rows []LargeRow, filter, sortKey, sortDir string) []LargeRow {
	if filter != "" {
		f := strings.ToLower(filter)
		filtered := rows[:0]
		for _, r := range rows {
			if strings.Contains(strings.ToLower(r.Name), f) ||
				strings.Contains(strings.ToLower(r.Email), f) {
				filtered = append(filtered, r)
			}
		}
		rows = filtered
	}
	if sortKey != "" {
		slices.SortFunc(rows, func(a, b LargeRow) int {
			switch sortKey {
			case largeTableSortByName:
				return strings.Compare(a.Name, b.Name)
			case largeTableSortByEmail:
				return strings.Compare(a.Email, b.Email)
			case largeTableSortByStatus:
				return strings.Compare(a.Status, b.Status)
			case largeTableSortByScore:
				return cmp.Compare(a.Score, b.Score)
			}
			return 0
		})
		if sortDir == largeTableSortDesc {
			slices.Reverse(rows)
		}
	}
	return rows
}

// refreshView rebuilds the view and keeps the loaded prefix. Items holds only
// the first Loaded rows of the sorted, filtered view, so the browser never
// receives more rows than the stream has pushed.
func (c *LargeTableController) refreshView(state LargeTableState) LargeTableState {
	snap := c.snapshot()
	view := c.applyView(snap, state.Filter, state.SortKey, state.SortDir)
	state.Total = len(snap)
	state.Matches = len(view)
	state.Loaded = min(max(state.Loaded, largeTablePage), state.Matches)
	state.Items = view[:state.Loaded]
	return state
}

// restartView shows the first page of the current view and streams the rest.
// Sort, filter and reset use it because the old prefix no longer applies.
func (c *LargeTableController) restartView(state LargeTableState, ctx *livetemplate.Context) LargeTableState {
	state.Loaded = 0
	return c.startStream(c.refreshView(state), ctx)
}

// startStream pushes rows after Loaded, one page per TriggerAction, until the
// table holds largeTablePushCap rows. Past the cap the reader loads more by
// scrolling to the sentinel (LoadMore). Gen is bumped on every start, so an
// older stream still running in another goroutine finds a stale generation and
// does nothing. The loop is bounded by the row count at start, so it ends even
// if the session is gone.
func (c *LargeTableController) startStream(state LargeTableState, ctx *livetemplate.Context) LargeTableState {
	state.Gen++
	session := ctx.Session()
	target := min(state.Matches, largeTablePushCap)
	if session == nil || state.Loaded >= target {
		return state
	}
	ticks := (target - state.Loaded + largeTablePage - 1) / largeTablePage
	gen := state.Gen
	go func() {
		for i := 0; i < ticks; i++ {
			time.Sleep(largeTablePushDelay)
			if err := session.TriggerAction("loadChunk", map[string]any{"gen": gen}); err != nil {
				return
			}
		}
	}()
	return state
}

func (c *LargeTableController) Mount(state LargeTableState, ctx *livetemplate.Context) (LargeTableState, error) {
	return c.refreshView(state), nil
}

// OnConnect starts the push stream on the WebSocket connection. Mount runs
// before the connection exists, so a stream started there would find no
// connection to push to.
func (c *LargeTableController) OnConnect(state LargeTableState, ctx *livetemplate.Context) (LargeTableState, error) {
	return c.startStream(c.refreshView(state), ctx), nil
}

// LoadChunk is the push stream's action. A chunk from an older stream
// (Gen mismatch) is ignored.
func (c *LargeTableController) LoadChunk(state LargeTableState, ctx *livetemplate.Context) (LargeTableState, error) {
	if ctx.GetInt("gen") != state.Gen {
		return state, nil
	}
	state.Loaded += largeTablePage
	return c.refreshView(state), nil
}

// LoadMore appends the next page when the reader scrolls to the sentinel.
// Wired by the framework to the lvt-scroll-sentinel element.
func (c *LargeTableController) LoadMore(state LargeTableState, ctx *livetemplate.Context) (LargeTableState, error) {
	state.Loaded += largeTablePage
	return c.refreshView(state), nil
}

// Change handles the filter input. Auto-wired by the framework on inputs
// with name="filter" (300ms debounce).
func (c *LargeTableController) Change(state LargeTableState, ctx *livetemplate.Context) (LargeTableState, error) {
	if ctx.Has("filter") {
		state.Filter = ctx.GetString("filter")
	}
	return c.restartView(state, ctx), nil
}

// Sort toggles direction on the same column or sorts ascending on a new one.
// Wired to a button with name="sort" carrying the column key in `value`.
func (c *LargeTableController) Sort(state LargeTableState, ctx *livetemplate.Context) (LargeTableState, error) {
	key := ctx.GetString("value")
	if key == "" {
		return state, nil
	}
	if state.SortKey == key && state.SortDir == largeTableSortAsc {
		state.SortDir = largeTableSortDesc
	} else {
		state.SortKey = key
		state.SortDir = largeTableSortAsc
	}
	return c.restartView(state, ctx), nil
}

// AppendN adds largeTableAppendBatch rows to the end of the table. The
// stream restarts because the new rows may lie past the end of a finished one.
func (c *LargeTableController) AppendN(state LargeTableState, ctx *livetemplate.Context) (LargeTableState, error) {
	c.mu.Lock()
	for i := 0; i < largeTableAppendBatch; i++ {
		id := c.nextID
		c.nextID++
		c.rows = append(c.rows, LargeRow{
			ID:     fmt.Sprintf("row-%05d", id),
			Name:   fmt.Sprintf("User %05d", id),
			Email:  fmt.Sprintf("user%05d@example.com", id),
			Status: largeTableStatuses[id%len(largeTableStatuses)],
			Score:  (id * 37) % 1000,
		})
	}
	c.mu.Unlock()
	return c.startStream(c.refreshView(state), ctx), nil
}

// UpdateRandomRow increments Score on a random row. The streaming-range
// proposal's worst-case workload for whole-item updates: a single field
// change still emits one ["u"] op carrying every dynamic position. Closes
// Open Question 2 — the wire cost measured here decides whether a future
// targeted-field op is needed.
func (c *LargeTableController) UpdateRandomRow(state LargeTableState, ctx *livetemplate.Context) (LargeTableState, error) {
	c.mu.Lock()
	if len(c.rows) > 0 {
		idx := c.rng.Intn(len(c.rows))
		c.rows[idx].Score = (c.rows[idx].Score + 1) % 1000
	}
	c.mu.Unlock()
	return c.refreshView(state), nil
}

// Delete removes the row whose ID matches the clicked button's value.
func (c *LargeTableController) Delete(state LargeTableState, ctx *livetemplate.Context) (LargeTableState, error) {
	id := ctx.GetString("value")
	c.mu.Lock()
	c.rows = slices.DeleteFunc(c.rows, func(r LargeRow) bool { return r.ID == id })
	c.mu.Unlock()
	return c.refreshView(state), nil
}

// Reset restores the seed dataset and clears filter/sort.
func (c *LargeTableController) Reset(state LargeTableState, ctx *livetemplate.Context) (LargeTableState, error) {
	c.mu.Lock()
	c.rows = largeTableSeed(c.seedSize)
	c.nextID = c.seedSize + 1
	c.mu.Unlock()
	state.Filter = ""
	state.SortKey = ""
	state.SortDir = ""
	return c.restartView(state, ctx), nil
}

func largeTableHandler() http.Handler {
	tmpl := newLayoutTmpl("templates/layout.tmpl", "templates/lists/large-table.tmpl")
	return tmpl.Handle(newLargeTableController(), livetemplate.AsState(&LargeTableState{
		Title:    "Large Table",
		Category: "Lists & Data",
	}))
}

// <<< region:large-table

// --- Pattern #37: Clickable Row ---

// >>> region:clickable-row
type ClickableRowController struct{}

func (c *ClickableRowController) Open(state ClickableRowState, ctx *livetemplate.Context) (ClickableRowState, error) {
	state.OpenID = ctx.GetString("value")
	return state, nil
}

func (c *ClickableRowController) Delete(state ClickableRowState, ctx *livetemplate.Context) (ClickableRowState, error) {
	id := ctx.GetString("value")
	state.Contacts = slices.DeleteFunc(state.Contacts, func(contact Contact) bool { return contact.ID == id })
	return state, nil
}

func clickableRowHandler() http.Handler {
	tmpl := newLayoutTmpl("templates/layout.tmpl", "templates/lists/clickable-row.tmpl")
	return tmpl.Handle(&ClickableRowController{}, livetemplate.AsState(&ClickableRowState{
		Title:    "Clickable Row",
		Category: "Lists & Data",
		Contacts: sampleContacts(),
	}))
}

// <<< region:clickable-row
