package main

import (
	"testing"
	"time"
	"unsafe"
)

const audioDefaults = "AudioEngine.exe,LineInputLowLatency.exe,audiodg.exe"

func TestAudioWatch(t *testing.T) {
	if unsafe.Sizeof(threadInfo{}) != 80 {
		t.Fatal("wrong SYSTEM_THREAD_INFORMATION layout")
	}
	w := newAudioWatch(audioDefaults)
	defer w.close()
	now := time.Now()
	w.cpus(now)
	known := len(w.threads) > 0
	w.cpus(now.Add(time.Minute))
	if known && w.scans != 1 {
		t.Errorf("%d searches although the threads are known", w.scans)
	}
	if w.cpus(now.Add(fullScan)); w.scans < 2 {
		t.Error("no new search")
	}
}

func BenchmarkAudioScan(b *testing.B) {
	w := newAudioWatch(audioDefaults)
	for b.Loop() {
		w.scan()
	}
	w.close()
}

func BenchmarkAudioKnown(b *testing.B) {
	w := newAudioWatch(audioDefaults)
	w.scan()
	b.ReportMetric(float64(len(w.threads)), "threads")
	for b.Loop() {
		w.preferred()
	}
	w.close()
}

func BenchmarkHelperCheck(b *testing.B) {
	for b.Loop() {
		eachProcess([]string{hpHelper}, func(uint32) {})
	}
}
