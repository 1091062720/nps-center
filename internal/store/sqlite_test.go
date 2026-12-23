package store

import (
	"testing"
	"time"

	"nps-center/internal/crypto"
	"nps-center/internal/model"
)

func TestStoreNodeAndSamples(t *testing.T) {
	dir := t.TempDir()
	box, err := crypto.LoadOrCreate(dir)
	if err != nil {
		t.Fatal(err)
	}
	st, err := Open(dir, box)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	created, err := st.EnsureAdmin("admin", "secret123")
	if err != nil || !created {
		t.Fatalf("EnsureAdmin failed: %v %v", created, err)
	}
	ok, err := st.VerifyUser("admin", "secret123")
	if err != nil || !ok {
		t.Fatalf("VerifyUser failed: %v %v", ok, err)
	}

	id, err := st.CreateNode(&model.Node{
		Name:        "Node-A",
		Host:        "1.2.3.4",
		WebPort:     2628,
		AuthKey:     "my-auth-key",
		SSHAuthType: "password",
		SSHSecret:   "my-ssh-pass",
	})
	if err != nil || id <= 0 {
		t.Fatalf("CreateNode: %v %d", err, id)
	}
	got, err := st.GetNode(id)
	if err != nil {
		t.Fatal(err)
	}
	if got.AuthKey != "my-auth-key" || got.SSHSecret != "my-ssh-pass" || !got.HasSSHSecret {
		t.Fatalf("credentials mismatch: %+v", got)
	}

	now := time.Now().Unix()
	if err := st.InsertSample(model.NodeSample{NodeID: id, TS: now - 60, Online: true, CPU: 12.5, Mem: 35, ActiveConns: 10, IOSend: 1000, IORecv: 2000}); err != nil {
		t.Fatal(err)
	}
	if err := st.InsertSample(model.NodeSample{NodeID: id, TS: now, Online: true, CPU: 18.0, Mem: 36, ActiveConns: 15, IOSend: 1500, IORecv: 2500}); err != nil {
		t.Fatal(err)
	}
	samples, err := st.QuerySamples(id, now-120, now+10)
	if err != nil || len(samples) != 2 {
		t.Fatalf("QuerySamples: %v len=%d", err, len(samples))
	}
	sp := st.RecentSparkline(id, 10)
	if len(sp) != 2 || sp[0] != 3000 || sp[1] != 4000 {
		t.Fatalf("sparkline mismatch: %v", sp)
	}
}
