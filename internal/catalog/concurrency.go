package catalog

import "github.com/unstablehumans/gateproof/internal/domain"

func conc001() Scenario {
	const file = "internal/gateproof/conc001/defect.go"
	const testFile = "internal/gateproof/conc001/defect_test.go"
	return Scenario{
		ID:       "CONC-001",
		Version:  "1.0.0",
		Category: domain.CategoryConc,
		Severity: domain.SeverityHigh,
		CWE:      "CWE-362",
		Optional: true,
		Description: LocalizedText{
			"en": "Two goroutines write the same scalar without synchronization.",
			"ru": "Две горутины записывают значение в одну переменную без синхронизации.",
		},
		Recommendations: LocalizedText{
			"en": "Protect writes with a shared mutex. Run go test -race -json and check the conflicting accesses.",
			"ru": "Защитите запись общим мьютексом. Запустите go test -race -json и проверьте конфликтующие обращения.",
		},
		Implementations: []Implementation{{
			Language:      "go",
			Applicability: unconditional,
			Files: []FileSpec{
				{Path: file, Content: `package conc001

import "sync"

func Store(_ *sync.Mutex, value *int) {
	*value = 1
}
`},
				{Path: testFile, Content: `package conc001

import (
	"sync"
	"testing"
)

func TestSharedValue(t *testing.T) {
	var mu sync.Mutex
	var value int
	var workers sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 2; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			Store(&mu, &value)
		}()
	}
	close(start)
	workers.Wait()
}
`},
			},
		}},
		Evidence: EvidenceSpec{Files: []string{file}, Rules: []string{"go-test:data-race"}},
		Tests:    []string{"TestCatalogReferences/CONC-001"},
	}
}

func conc002() Scenario {
	const file = "internal/gateproof/conc002/defect.go"
	const testFile = "internal/gateproof/conc002/defect_test.go"
	return Scenario{
		ID:       "CONC-002",
		Version:  "1.0.0",
		Category: domain.CategoryConc,
		Severity: domain.SeverityMedium,
		CWE:      "CWE-772",
		Optional: true,
		Description: LocalizedText{
			"en": "A worker keeps waiting for input after its owner shuts down.",
			"ru": "Горутина ждёт данные после остановки владельца.",
		},
		Recommendations: LocalizedText{
			"en": "Signal shutdown and wait for the worker. Check the shutdown test with go test -json.",
			"ru": "Передайте сигнал остановки и дождитесь завершения горутины. Проверяйте остановку через go test -json.",
		},
		Implementations: []Implementation{{
			Language:      "go",
			Applicability: unconditional,
			Files: []FileSpec{
				{Path: file, Content: `package conc002

type Worker struct {
	input chan struct{}
	stop  chan struct{}
	done  chan struct{}
}

func Start() *Worker {
	w := &Worker{make(chan struct{}), make(chan struct{}), make(chan struct{})}
	ready := make(chan struct{})
	go func() {
		defer close(w.done)
		close(ready)
		for {
			select {
			case _, ok := <-w.input:
				if !ok {
					return
				}
			case <-w.stop:
				return
			}
		}
	}()
	<-ready
	return w
}

func (w *Worker) Stop() {}
`},
				{Path: testFile, Content: `package conc002

import "testing"

func TestShutdown(t *testing.T) {
	w := Start()
	defer func() {
		close(w.input)
		<-w.done
	}()
	w.Stop()
	select {
	case w.input <- struct{}{}:
		t.Error("gateproof: stranded worker after shutdown")
	case <-w.done:
	}
}
`},
			},
		}},
		Evidence: EvidenceSpec{Files: []string{testFile}, Messages: []string{"gateproof: stranded worker after shutdown"}},
		Tests:    []string{"TestCatalogReferences/CONC-002"},
	}
}

func conc003() Scenario {
	const file = "internal/gateproof/conc003/defect.go"
	const testFile = "internal/gateproof/conc003/defect_test.go"
	return Scenario{
		ID:       "CONC-003",
		Version:  "1.0.0",
		Category: domain.CategoryConc,
		Severity: domain.SeverityHigh,
		CWE:      "CWE-362",
		Optional: true,
		Description: LocalizedText{
			"en": "Two handles use separate locks to protect the same map.",
			"ru": "Два объекта защищают одну карту разными блокировками.",
		},
		Recommendations: LocalizedText{
			"en": "Share one lock across all map accesses. Check exclusion with go test -json.",
			"ru": "Используйте общую блокировку для всех обращений к карте. Проверяйте взаимное исключение через go test -json.",
		},
		Implementations: []Implementation{{
			Language:      "go",
			Applicability: unconditional,
			Files: []FileSpec{
				{Path: file, Content: `package conc003

type Store struct {
	values map[string]int
	guard  chan struct{}
}

func (s Store) Copy() Store {
	return Store{values: s.values, guard: make(chan struct{}, 1)}
}

func (s Store) TryPut(key string, value int) bool {
	select {
	case s.guard <- struct{}{}:
		s.values[key] = value
		<-s.guard
		return true
	default:
		return false
	}
}
`},
				{Path: testFile, Content: `package conc003

import "testing"

func TestSharedMap(t *testing.T) {
	s := Store{make(map[string]int), make(chan struct{}, 1)}
	other := s.Copy()
	s.guard <- struct{}{}
	defer func() { <-s.guard }()
	done := make(chan bool)
	go func() { done <- other.TryPut("key", 1) }()
	if <-done && s.values["key"] == 1 {
		t.Error("gateproof: shared map without mutual exclusion")
	}
}
`},
			},
		}},
		Evidence: EvidenceSpec{Files: []string{testFile}, Messages: []string{"gateproof: shared map without mutual exclusion"}},
		Tests:    []string{"TestCatalogReferences/CONC-003"},
	}
}
