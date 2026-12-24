// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package store_test

import (
	"sync"
	"testing"

	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
)

// TestSetWAVersionWhileConnecting changes the version while other goroutines build login
// payloads, as happens when one client is rejected as outdated and the rest are connecting.
// Run with -race.
func TestSetWAVersionWhileConnecting(t *testing.T) {
	original := store.GetWAVersion()
	defer store.SetWAVersion(original)

	jid := types.NewJID("1000", types.DefaultUserServer)
	device := &store.Device{ID: &jid}
	var wg sync.WaitGroup
	for i := range uint32(50) {
		wg.Go(func() { store.SetWAVersion(store.WAVersionContainer{2, 3000, i + 1}) })
		wg.Go(func() {
			if v := device.GetClientPayload().GetUserAgent().GetAppVersion(); v.GetPrimary() != 2 || v.GetSecondary() != 3000 {
				t.Errorf("payload has a torn version: %v", v)
			}
			_ = store.GetWAVersion()
		})
	}
	wg.Wait()

	want := store.WAVersionContainer{2, 3000, 4242}
	store.SetWAVersion(want)
	if got := device.GetClientPayload().GetUserAgent().GetAppVersion().GetTertiary(); got != want[2] {
		t.Errorf("payload uses version %d after SetWAVersion, want %d", got, want[2])
	}
}
