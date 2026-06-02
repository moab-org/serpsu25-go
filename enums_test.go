package serpsu25

import (
	"encoding/json"
	"testing"
)

func TestResumeMode_JSON(t *testing.T) {
	b, _ := json.Marshal(ResumeContinue)
	if string(b) != `"Continue"` {
		t.Fatalf("got %s", b)
	}
	var m ResumeMode
	if err := json.Unmarshal([]byte(`"Fresh"`), &m); err != nil || m != ResumeFresh {
		t.Fatalf("m=%d err=%v", m, err)
	}
}

func TestQuickFilter_JSON(t *testing.T) {
	b, _ := json.Marshal(QuickFilterStrongDown)
	if string(b) != `"StrongDown"` {
		t.Fatalf("got %s", b)
	}
	var f QuickFilter
	if err := json.Unmarshal([]byte(`"Top10In"`), &f); err != nil || f != QuickFilterTop10In {
		t.Fatalf("f=%d err=%v", f, err)
	}
	if err := json.Unmarshal([]byte(`"Nope"`), &f); err == nil {
		t.Fatal("want error on unknown QuickFilter")
	}
}

func TestEndpointType_JSONAndMapKey(t *testing.T) {
	b, _ := json.Marshal(EndpointTypeWordStat)
	if string(b) != `"WordStat"` {
		t.Fatalf("got %s", b)
	}
	var e EndpointType
	if err := json.Unmarshal([]byte(`"Yandex"`), &e); err != nil || e != EndpointTypeYandex {
		t.Fatalf("e=%d err=%v", e, err)
	}

	m := map[EndpointType]int{EndpointTypeGoogle: 7}
	mb, err := json.Marshal(m)
	if err != nil || string(mb) != `{"Google":7}` {
		t.Fatalf("map marshal got %s err=%v", mb, err)
	}
	var back map[EndpointType]int
	if err := json.Unmarshal([]byte(`{"WordStat":3}`), &back); err != nil || back[EndpointTypeWordStat] != 3 {
		t.Fatalf("map unmarshal back=%v err=%v", back, err)
	}
}

func TestIntEnums_WireValues(t *testing.T) {
	b, _ := json.Marshal(struct {
		S SessionStatus `json:"s"`
		D Device        `json:"d"`
	}{S: SessionStatusQueued, D: DevicePhone})
	if string(b) != `{"s":8,"d":2}` {
		t.Fatalf("int enums got %s", b)
	}
}
