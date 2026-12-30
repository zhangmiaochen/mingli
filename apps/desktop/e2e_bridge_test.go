//go:build e2e

package main

// Desktop browser E2E bridge, built only with the e2e tag so the default
// `go test ./...` suite keeps its original test set. It serves frontend/dist
// plus a minimal Wails-compatible /wails/runtime RPC endpoint backed by the
// real PlatformService, so a headless Edge run exercises the generated
// bindings, the Vue workbench and the Go/SQLite/crypto stack together.
//
// Start it from apps/desktop with MINGLI_DESKTOP_E2E_BRIDGE=1 and an isolated
// MINGLI_DESKTOP_DB, then run apps/desktop/e2e/run-e2e.mjs (or
// scripts/desktop-e2e.ps1, which wires both sides and the test key together).

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"testing"

	"mingli.local/platform/pkg/core/calendar"
)

type e2eEnvelope struct {
	Object int `json:"object"`
	Method int `json:"method"`
	Args   struct {
		CallID   string            `json:"call-id"`
		MethodID int               `json:"methodID"`
		Args     []json.RawMessage `json:"args"`
	} `json:"args"`
}

func e2eDecode(args []json.RawMessage, index int, destination any) error {
	if index >= len(args) {
		return fmt.Errorf("缺少第 %d 个参数", index)
	}
	if err := json.Unmarshal(args[index], destination); err != nil {
		return fmt.Errorf("第 %d 个参数无效: %w", index, err)
	}
	return nil
}

func e2eWriteError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnprocessableEntity)
	_ = json.NewEncoder(w).Encode(map[string]any{"kind": "RuntimeError", "message": err.Error()})
}

func e2eDispatch(service *PlatformService, methodID int, args []json.RawMessage) (any, error) {
	switch methodID {
	case 1973676460: // Status
		return service.Status()
	case 3539781513: // RecordCheck
		var note string
		if err := e2eDecode(args, 0, &note); err != nil {
			return nil, err
		}
		return service.RecordCheck(note)
	case 4294770599: // ListChecks
		var limit int
		if err := e2eDecode(args, 0, &limit); err != nil {
			return nil, err
		}
		return service.ListChecks(limit)
	case 775856507: // CreateProfile
		var input ProfileInput
		var birth BirthInput
		if err := e2eDecode(args, 0, &input); err != nil {
			return nil, err
		}
		if err := e2eDecode(args, 1, &birth); err != nil {
			return nil, err
		}
		return service.CreateProfile(input, birth)
	case 2323836336: // ListProfiles
		return service.ListProfiles()
	case 1097876787: // GetProfile
		var id string
		if err := e2eDecode(args, 0, &id); err != nil {
			return nil, err
		}
		return service.GetProfile(id)
	case 1818817350: // DeleteProfile
		var id string
		if err := e2eDecode(args, 0, &id); err != nil {
			return nil, err
		}
		if err := service.DeleteProfile(id); err != nil {
			return nil, err
		}
		return map[string]any{}, nil
	case 1207296782: // AddBirthVersion
		var id string
		var birth BirthInput
		if err := e2eDecode(args, 0, &id); err != nil {
			return nil, err
		}
		if err := e2eDecode(args, 1, &birth); err != nil {
			return nil, err
		}
		return service.AddBirthVersion(id, birth)
	case 167497755: // ConvertCalendar
		var input calendar.Input
		if err := e2eDecode(args, 0, &input); err != nil {
			return nil, err
		}
		return service.ConvertCalendar(input)
	case 4096266004: // SaveCalendarRecord
		var input calendar.Input
		var profileID string
		if err := e2eDecode(args, 0, &input); err != nil {
			return nil, err
		}
		if err := e2eDecode(args, 1, &profileID); err != nil {
			return nil, err
		}
		return service.SaveCalendarRecord(input, profileID)
	case 1470905250: // ListCalendarRecords
		var query CalendarRecordQuery
		if err := e2eDecode(args, 0, &query); err != nil {
			return nil, err
		}
		return service.ListCalendarRecords(query)
	case 3476347125: // GetCalendarRecord
		var id string
		if err := e2eDecode(args, 0, &id); err != nil {
			return nil, err
		}
		return service.GetCalendarRecord(id)
	case 3303607661: // RunOfflineVerification
		return service.RunOfflineVerification()
	case 983211063: // ListVerificationRuns
		var limit int
		if err := e2eDecode(args, 0, &limit); err != nil {
			return nil, err
		}
		return service.ListVerificationRuns(limit)
	case 3534762384: // GetDataPackageStatus
		return service.GetDataPackageStatus()
	case 3544349338: // DownloadDataPackage
		var rawURL, expectedSHA string
		if err := e2eDecode(args, 0, &rawURL); err != nil {
			return nil, err
		}
		if err := e2eDecode(args, 1, &expectedSHA); err != nil {
			return nil, err
		}
		return service.DownloadDataPackage(rawURL, expectedSHA)
	case 1005158824: // ListDataPackageRecords
		var query DataPackageQuery
		if err := e2eDecode(args, 0, &query); err != nil {
			return nil, err
		}
		return service.ListDataPackageRecords(query)
	case 1010788534: // ListDataPackageHistory
		var limit int
		if err := e2eDecode(args, 0, &limit); err != nil {
			return nil, err
		}
		return service.ListDataPackageHistory(limit)
	default:
		return nil, fmt.Errorf("unknown method id %d", methodID)
	}
}

func TestE2EBridge(t *testing.T) {
	if os.Getenv("MINGLI_DESKTOP_E2E_BRIDGE") != "1" {
		t.Skip("local E2E bridge is disabled")
	}
	addr := os.Getenv("MINGLI_DESKTOP_E2E_ADDR")
	if addr == "" {
		addr = "127.0.0.1:18765"
	}
	packageBytes := testPackageBytes(t, "e2e-2026.12.30")

	service := NewPlatformService()
	t.Cleanup(service.shutdown)
	if _, err := service.ensureStore(); err != nil {
		t.Fatalf("E2E bridge failed to open the local store: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/wails/runtime", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var envelope e2eEnvelope
		if err := json.NewDecoder(r.Body).Decode(&envelope); err != nil {
			e2eWriteError(w, fmt.Errorf("runtime 请求 JSON 无效: %w", err))
			return
		}
		if envelope.Object != 0 || envelope.Method != 0 {
			e2eWriteError(w, fmt.Errorf("不支持的 runtime 对象 %d / 方法 %d", envelope.Object, envelope.Method))
			return
		}
		result, err := e2eDispatch(service, envelope.Args.MethodID, envelope.Args.Args)
		if err != nil {
			e2eWriteError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})
	mux.HandleFunc("/e2e/package.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(packageBytes)
	})
	mux.HandleFunc("/wails/custom.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript")
		_, _ = w.Write([]byte("/* local E2E bridge: no event websocket */"))
	})
	mux.Handle("/", http.FileServer(http.Dir("frontend/dist")))

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatalf("E2E bridge listen %s: %v", addr, err)
	}
	fmt.Fprintf(os.Stderr, "E2E bridge listening on http://%s\n", addr)
	if err := http.Serve(listener, mux); err != nil && !errors.Is(err, http.ErrServerClosed) {
		t.Fatalf("E2E bridge server error: %v", err)
	}
}
