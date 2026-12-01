package porttest

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

// WorkHarness is an empty WorkStore with the journal it writes to. SetPrefixCounter and
// SetLastItem move the allocation counters, so the exhaustion rules can be reached.
type WorkHarness struct {
	Store            ports.WorkStore
	Stream           ports.EventStream
	SetPrefixCounter func(t *testing.T, n int64)
	SetLastItem      func(t *testing.T, project domain.ProjectKey, n int)
}

// WorkStore runs the Work storage contract (ADR-0070 §1, §2, §4, §5; ADR-0074 §1) against
// newHarness.
func WorkStore(t *testing.T, newHarness func(t *testing.T) WorkHarness) {
	ctx := context.Background()
	pa := domain.ProjectKey("ssh://github.com/acme/a#0123456789abcdef0123456789abcdef01234567")
	pb := domain.ProjectKey("ssh://github.com/acme/b#0123456789abcdef0123456789abcdef01234567")
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	id := func(n int) string { return fmt.Sprintf("01K%023d", n) }
	pkg := func(n, version int) domain.WorkPackage {
		return domain.WorkPackage{ID: id(n), Title: fmt.Sprintf("Package %d", n), Summary: "Goal.", Status: domain.WPPlanned,
			Version: version, CreatedAt: at, UpdatedAt: at.Add(time.Duration(version-1) * time.Minute)}
	}
	item := func(n, pkgN, version int, key domain.WorkKey) domain.WorkItem {
		return domain.WorkItem{ID: id(n), Key: key, PackageID: id(pkgN), Title: fmt.Sprintf("Item %d", n), Status: domain.WITodo,
			Owner: domain.WorkOwner{Kind: domain.OwnerHuman}, Version: version, CreatedAt: at, UpdatedAt: at.Add(time.Duration(version-1) * time.Minute)}
	}
	cmd := func(key string) domain.CommandRecord {
		return domain.CommandRecord{Name: "work.test", Key: key, Fingerprint: "fp-" + key, Result: []byte(`{"key":"` + key + `"}`), At: at}
	}
	pkgWrite := func(key string, p domain.WorkPackage) ports.WorkWrite {
		return ports.WorkWrite{Command: cmd(key), Package: &p, Change: domain.ChangeEvent{Type: domain.ChangeWorkPackage,
			ResourceType: ports.WorkPackageResource, ResourceID: p.ID, CorrelationID: key, At: at,
			Data: []byte(fmt.Sprintf(`{"id":%q,"version":%d}`, p.ID, p.Version))}}
	}
	itemWrite := func(key string, it domain.WorkItem) ports.WorkWrite {
		return ports.WorkWrite{Command: cmd(key), Item: &it, Change: domain.ChangeEvent{Type: domain.ChangeWorkItem,
			ResourceType: ports.WorkItemResource, ResourceID: it.ID, CorrelationID: key, At: at,
			Data: []byte(fmt.Sprintf(`{"id":%q,"version":%d}`, it.ID, it.Version))}}
	}
	write := func(w ports.WorkWrite) func(ports.WorkState) (ports.WorkWrite, error) {
		return func(ports.WorkState) (ports.WorkWrite, error) { return w, nil }
	}
	// create allocates a key and creates Item n in Package pkgN, returning its key.
	create := func(t *testing.T, s ports.WorkStore, project domain.ProjectKey, n, pkgN int) domain.WorkKey {
		t.Helper()
		var key domain.WorkKey
		err := s.MutateWork(ctx, project, true, func(st ports.WorkState) (ports.WorkWrite, error) {
			key = st.NextKey
			return itemWrite(fmt.Sprintf("item-%d", n), item(n, pkgN, 1, key)), nil
		})
		if err != nil {
			t.Fatalf("create item %d: %v", n, err)
		}
		return key
	}
	mustPackage := func(t *testing.T, s ports.WorkStore, project domain.ProjectKey, n int) {
		t.Helper()
		if err := s.MutateWork(ctx, project, false, write(pkgWrite(fmt.Sprintf("pkg-%d", n), pkg(n, 1)))); err != nil {
			t.Fatalf("create package %d: %v", n, err)
		}
	}
	events := func(t *testing.T, stream ports.EventStream, project domain.ProjectKey) []domain.StreamEvent {
		t.Helper()
		page, err := stream.ReadEvents(ctx, domain.EventQuery{ProjectID: string(project), Limit: 1000}, time.Now(), domain.CompactReplayWindow)
		if err != nil {
			t.Fatal(err)
		}
		return page.Events
	}
	state := func(t *testing.T, s ports.WorkStore, project domain.ProjectKey) ports.WorkState {
		t.Helper()
		st, err := s.Work(ctx, project)
		if err != nil {
			t.Fatal(err)
		}
		return st
	}
	// unchanged asserts that a refused write left the Work, the journal and the command namespace
	// as they were.
	unchanged := func(t *testing.T, h WorkHarness, project domain.ProjectKey, before ports.WorkState, journal int, key string) {
		t.Helper()
		if after := state(t, h.Store, project); fmt.Sprint(after) != fmt.Sprint(before) {
			t.Errorf("work changed:\n%+v\n%+v", before, after)
		}
		if got := len(events(t, h.Stream, project)); got != journal {
			t.Errorf("journal has %d events, want %d", got, journal)
		}
		if _, err := h.Store.Command(ctx, "work.test", key); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("command %q recorded: %v", key, err)
		}
	}

	t.Run("an unknown Project has no Work", func(t *testing.T) {
		h := newHarness(t)
		if st := state(t, h.Store, pa); len(st.Packages) != 0 || len(st.Items) != 0 || st.NextKey != "" {
			t.Fatalf("state: %+v", st)
		}
	})

	t.Run("writes commit the record, the outcome and one change Event together", func(t *testing.T) {
		h := newHarness(t)
		mustPackage(t, h.Store, pa, 1)
		p2 := pkg(1, 2)
		p2.Status, p2.Title = domain.WPActive, "Renamed"
		if err := h.Store.MutateWork(ctx, pa, false, write(pkgWrite("pkg-1-v2", p2))); err != nil {
			t.Fatal(err)
		}
		it := item(10, 1, 1, "")
		err := h.Store.MutateWork(ctx, pa, true, func(st ports.WorkState) (ports.WorkWrite, error) {
			if len(st.Packages) != 1 || st.Packages[0].Version != 2 {
				return ports.WorkWrite{}, fmt.Errorf("decide saw %+v", st.Packages)
			}
			it.Key = st.NextKey
			it.Intent, it.Owner.Label, it.WorkflowID = "Do it.", "Alex", "release-check"
			it.Status, it.BlockedReason = domain.WIBlocked, "waiting on review"
			return itemWrite("item-10", it), nil
		})
		if err != nil {
			t.Fatal(err)
		}
		st := state(t, h.Store, pa)
		if len(st.Packages) != 1 || st.Packages[0].Title != "Renamed" || st.Packages[0].Status != domain.WPActive || st.Packages[0].Version != 2 ||
			!st.Packages[0].UpdatedAt.Equal(p2.UpdatedAt) || !st.Packages[0].CreatedAt.Equal(at) || st.Packages[0].Summary != "Goal." {
			t.Fatalf("package: %+v", st.Packages)
		}
		if len(st.Items) != 1 {
			t.Fatalf("items: %+v", st.Items)
		}
		got := st.Items[0]
		if got.Key != "P1-1" || got.Intent != "Do it." || got.Owner != (domain.WorkOwner{Kind: domain.OwnerHuman, Label: "Alex"}) || got.WorkflowID != "release-check" ||
			got.Status != domain.WIBlocked || got.BlockedReason != "waiting on review" || got.Version != 1 || !got.CreatedAt.Equal(at) || len(got.DependsOn) != 0 {
			t.Fatalf("item: %+v", got)
		}
		if st.NextKey != "" {
			t.Errorf("a snapshot carries no allocation: %q", st.NextKey)
		}
		evs := events(t, h.Stream, pa)
		if len(evs) != 3 {
			t.Fatalf("events: %+v", evs)
		}
		for i, want := range []struct{ typ, res, id, key string }{
			{domain.ChangeWorkPackage, ports.WorkPackageResource, id(1), "pkg-1"},
			{domain.ChangeWorkPackage, ports.WorkPackageResource, id(1), "pkg-1-v2"},
			{domain.ChangeWorkItem, ports.WorkItemResource, id(10), "item-10"},
		} {
			c := evs[i].Change
			if c == nil || c.Type != want.typ || c.ResourceType != want.res || c.ResourceID != want.id || c.CorrelationID != want.key || evs[i].Seq <= 0 {
				t.Errorf("event %d: %+v", i, evs[i])
			}
		}
		rec, err := h.Store.Command(ctx, "work.test", "item-10")
		if err != nil || rec.Fingerprint != "fp-item-10" || string(rec.Result) != `{"key":"item-10"}` {
			t.Errorf("command: %+v %v", rec, err)
		}
		if st := state(t, h.Store, pb); len(st.Packages) != 0 || len(st.Items) != 0 || len(events(t, h.Stream, pb)) != 0 {
			t.Errorf("Project B sees Project A's Work: %+v", st)
		}
	})

	t.Run("keys come from one prefix per Project and one counter per Project", func(t *testing.T) {
		h := newHarness(t)
		mustPackage(t, h.Store, pa, 1)
		mustPackage(t, h.Store, pb, 2)
		keys := []domain.WorkKey{create(t, h.Store, pa, 10, 1), create(t, h.Store, pb, 20, 2), create(t, h.Store, pa, 11, 1), create(t, h.Store, pb, 21, 2)}
		if !slices.Equal(keys, []domain.WorkKey{"P1-1", "P2-1", "P1-2", "P2-2"}) {
			t.Fatalf("keys: %v", keys)
		}
		// A Project with only Packages reserves no prefix.
		pc := domain.ProjectKey("ssh://github.com/acme/c#0123456789abcdef0123456789abcdef01234567")
		mustPackage(t, h.Store, pc, 3)
		pd := domain.ProjectKey("ssh://github.com/acme/d#0123456789abcdef0123456789abcdef01234567")
		mustPackage(t, h.Store, pd, 4)
		if k := create(t, h.Store, pd, 40, 4); k != "P3-1" {
			t.Fatalf("Project D: %s", k)
		}
	})

	t.Run("a refused write keeps nothing, and its allocation is reused", func(t *testing.T) {
		h := newHarness(t)
		mustPackage(t, h.Store, pa, 1)
		create(t, h.Store, pa, 10, 1)
		mustPackage(t, h.Store, pb, 2)
		before, journal := state(t, h.Store, pa), len(events(t, h.Stream, pa))
		boom := errors.New("decide refused")
		var seen domain.WorkKey
		if err := h.Store.MutateWork(ctx, pb, true, func(st ports.WorkState) (ports.WorkWrite, error) {
			seen = st.NextKey
			return ports.WorkWrite{}, boom
		}); !errors.Is(err, boom) || seen != "P2-1" {
			t.Fatalf("decide error: %v, saw %q", err, seen)
		}
		next := item(11, 1, 1, "P1-2")
		cases := map[string]struct {
			allocate bool
			w        ports.WorkWrite
			want     error
		}{
			"duplicate command":          {true, func() ports.WorkWrite { w := itemWrite("x", next); w.Command = cmd("item-10"); return w }(), domain.ErrDuplicateCommand},
			"key not allocated":          {true, itemWrite("x", item(11, 1, 1, "P1-7")), domain.ErrInvalid},
			"unknown Package":            {true, itemWrite("x", item(11, 9, 1, "P1-2")), domain.ErrNotFound},
			"Package of another Project": {true, itemWrite("x", item(11, 2, 1, "P1-2")), domain.ErrNotFound},
			"package with allocation":    {true, pkgWrite("x", pkg(5, 1)), domain.ErrInvalid},
			"item without allocation":    {false, itemWrite("x", next), domain.ErrInvalid},
			"existing id":                {true, itemWrite("x", item(10, 1, 1, "P1-2")), domain.ErrExists},
			"invalid item":               {true, func() ports.WorkWrite { it := next; it.Title = " "; return itemWrite("x", it) }(), domain.ErrInvalid},
			"no command":                 {true, func() ports.WorkWrite { w := itemWrite("x", next); w.Command = domain.CommandRecord{}; return w }(), domain.ErrInvalid},
			"change of another record":   {true, func() ports.WorkWrite { w := itemWrite("x", next); w.Change.ResourceID = id(10); return w }(), domain.ErrInvalid},
			"package change for an item": {true, func() ports.WorkWrite { w := itemWrite("x", next); w.Change.Type = domain.ChangeWorkPackage; return w }(), domain.ErrInvalid},
			"both records":               {true, func() ports.WorkWrite { w := itemWrite("x", next); p := pkg(5, 1); w.Package = &p; return w }(), domain.ErrInvalid},
			"missing dependency":         {true, func() ports.WorkWrite { it := next; it.DependsOn = []string{id(99)}; return itemWrite("x", it) }(), domain.ErrInvalid},
		}
		for name, c := range cases {
			t.Run(name, func(t *testing.T) {
				if err := h.Store.MutateWork(ctx, pa, c.allocate, write(c.w)); !errors.Is(err, c.want) {
					t.Fatalf("want %v, got %v", c.want, err)
				}
				unchanged(t, h, pa, before, journal, "x")
			})
		}
		if k := create(t, h.Store, pa, 11, 1); k != "P1-2" {
			t.Errorf("a refused allocation was not reused: %s", k)
		}
		if k := create(t, h.Store, pb, 20, 2); k != "P2-1" {
			t.Errorf("a refused reservation was kept: %s", k)
		}
	})

	t.Run("updates need the previous version and keep identity", func(t *testing.T) {
		h := newHarness(t)
		mustPackage(t, h.Store, pa, 1)
		mustPackage(t, h.Store, pa, 2)
		create(t, h.Store, pa, 10, 1)
		v2 := item(10, 1, 2, "P1-1")
		v2.Status = domain.WIInProgress
		if err := h.Store.MutateWork(ctx, pa, false, write(itemWrite("item-10-v2", v2))); err != nil {
			t.Fatal(err)
		}
		before, journal := state(t, h.Store, pa), len(events(t, h.Stream, pa))
		for name, c := range map[string]struct {
			w    ports.WorkWrite
			want error
		}{
			"stale item version":    {itemWrite("x", v2), domain.ErrConflict},
			"skipped item version":  {itemWrite("x", item(10, 1, 4, "P1-1")), domain.ErrConflict},
			"stale package version": {pkgWrite("x", pkg(1, 1)), domain.ErrExists},
			"package version ahead": {pkgWrite("x", pkg(1, 3)), domain.ErrConflict},
			"unknown package":       {pkgWrite("x", pkg(7, 2)), domain.ErrNotFound},
			"unknown item":          {itemWrite("x", item(17, 1, 2, "P1-1")), domain.ErrNotFound},
			"key changed":           {itemWrite("x", item(10, 1, 3, "P1-9")), domain.ErrInvalid},
			"package changed":       {itemWrite("x", item(10, 2, 3, "P1-1")), domain.ErrInvalid},
			"creation time changed": {func() ports.WorkWrite {
				it := item(10, 1, 3, "P1-1")
				it.CreatedAt = at.Add(time.Hour)
				return itemWrite("x", it)
			}(), domain.ErrInvalid},
		} {
			t.Run(name, func(t *testing.T) {
				if err := h.Store.MutateWork(ctx, pa, false, write(c.w)); !errors.Is(err, c.want) {
					t.Fatalf("want %v, got %v", c.want, err)
				}
				unchanged(t, h, pa, before, journal, "x")
			})
		}
	})

	t.Run("the dependency graph stays acyclic and inside the Project", func(t *testing.T) {
		h := newHarness(t)
		mustPackage(t, h.Store, pa, 1)
		mustPackage(t, h.Store, pa, 2)
		mustPackage(t, h.Store, pb, 3)
		a, b := create(t, h.Store, pa, 10, 1), create(t, h.Store, pa, 11, 2)
		create(t, h.Store, pb, 30, 3)
		ab := item(10, 1, 2, a)
		ab.DependsOn = []string{id(11)}
		if err := h.Store.MutateWork(ctx, pa, false, write(itemWrite("a-on-b", ab))); err != nil {
			t.Fatalf("an edge across Packages of one Project: %v", err)
		}
		before, journal := state(t, h.Store, pa), len(events(t, h.Stream, pa))
		ba := item(11, 2, 2, b)
		ba.DependsOn = []string{id(10)}
		if err := h.Store.MutateWork(ctx, pa, false, write(itemWrite("x", ba))); !errors.Is(err, domain.ErrDependencyCycle) {
			t.Fatalf("cycle: %v", err)
		}
		unchanged(t, h, pa, before, journal, "x")
		ba.DependsOn = []string{id(30)}
		if err := h.Store.MutateWork(ctx, pa, false, write(itemWrite("x", ba))); !errors.Is(err, domain.ErrInvalid) {
			t.Fatalf("dependency in Project B: %v", err)
		}
		unchanged(t, h, pa, before, journal, "x")
		if got := state(t, h.Store, pa).Items[0].DependsOn; !slices.Equal(got, []string{id(11)}) {
			t.Errorf("dependsOn: %v", got)
		}
	})

	t.Run("concurrent writers are serialized per Project", func(t *testing.T) {
		h := newHarness(t)
		mustPackage(t, h.Store, pa, 1)
		mustPackage(t, h.Store, pb, 2)
		const n = 8
		var wg sync.WaitGroup
		keys := make(chan domain.WorkKey, 2*n)
		errs := make(chan error, 2*n)
		for i := range n {
			for _, p := range []struct {
				project domain.ProjectKey
				pkg     int
			}{{pa, 1}, {pb, 2}} {
				wg.Add(1)
				go func() {
					defer wg.Done()
					num := 100 + i
					if p.project == pb {
						num = 200 + i
					}
					errs <- h.Store.MutateWork(ctx, p.project, true, func(st ports.WorkState) (ports.WorkWrite, error) {
						keys <- st.NextKey
						return itemWrite(fmt.Sprintf("c-%d", num), item(num, p.pkg, 1, st.NextKey)), nil
					})
				}()
			}
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			if err != nil {
				t.Fatal(err)
			}
		}
		for _, p := range []domain.ProjectKey{pa, pb} {
			st := state(t, h.Store, p)
			seen := map[domain.WorkKey]bool{}
			prefix := ""
			for _, it := range st.Items {
				if seen[it.Key] || (prefix != "" && it.Key.Prefix() != prefix) {
					t.Fatalf("keys of %s: %+v", p, st.Items)
				}
				seen[it.Key], prefix = true, it.Key.Prefix()
			}
			for i := 1; i <= n; i++ {
				if !seen[domain.WorkKey(fmt.Sprintf("%s-%d", prefix, i))] {
					t.Errorf("%s: no key %s-%d in %v", p, prefix, i, seen)
				}
			}
		}
		// Two edits of one version: exactly one commits.
		var wins, conflicts int
		var mu sync.Mutex
		for i := range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				st, err := h.Store.Work(ctx, pa)
				if err == nil {
					it := st.Items[0]
					it.Version, it.Title = 2, fmt.Sprintf("edit %d", i)
					err = h.Store.MutateWork(ctx, pa, false, write(itemWrite(fmt.Sprintf("edit-%d", i), it)))
				}
				mu.Lock()
				defer mu.Unlock()
				switch {
				case err == nil:
					wins++
				case errors.Is(err, domain.ErrConflict):
					conflicts++
				default:
					t.Error(err)
				}
			}()
		}
		wg.Wait()
		if wins != 1 || conflicts != 3 {
			t.Errorf("wins %d, conflicts %d", wins, conflicts)
		}
	})

	t.Run("allocation never wraps", func(t *testing.T) {
		h := newHarness(t)
		mustPackage(t, h.Store, pa, 1)
		mustPackage(t, h.Store, pb, 2)
		h.SetLastItem(t, pa, 0)
		create(t, h.Store, pa, 10, 1)
		h.SetLastItem(t, pa, domain.MaxWorkItemNumber-1)
		if k := create(t, h.Store, pa, 11, 1); k != domain.WorkKey(fmt.Sprintf("P1-%d", domain.MaxWorkItemNumber)) {
			t.Fatalf("last key: %s", k)
		}
		ran := false
		decide := func(ports.WorkState) (ports.WorkWrite, error) {
			ran = true
			return ports.WorkWrite{}, errors.New("unreachable")
		}
		if err := h.Store.MutateWork(ctx, pa, true, decide); !errors.Is(err, domain.ErrExhausted) || ran {
			t.Fatalf("past the last Item number: %v (decide ran %v)", err, ran)
		}
		h.SetPrefixCounter(t, domain.MaxWorkPrefixCounter)
		if err := h.Store.MutateWork(ctx, pb, true, decide); !errors.Is(err, domain.ErrExhausted) || ran {
			t.Fatalf("past the last prefix: %v (decide ran %v)", err, ran)
		}
		if err := h.Store.MutateWork(ctx, pa, false, write(pkgWrite("pkg-3", pkg(3, 1)))); err != nil {
			t.Fatalf("a Package needs no key: %v", err)
		}
	})
}
