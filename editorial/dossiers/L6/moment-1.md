# Moment 1: OOM guard, GPU kontejner umře dřív než SPARK

**Co se stalo.** 25. 9. 2026 se SPARK dvě hodiny točil v OOM livelocku a skončil u vypínače. <!-- fact: AiStack@0bb4d58951 2026-09-26 -->
Driver od 19:35 blokoval úlohy, mezi 20:09 a 21:56 OOM killer opakovaně zabíjel procesy s 1,3 MiB anon RSS a nic neuvolnil. Poslední zápis v logu je z 21:56, power-cycle přišel 26. 9. v 11:19. <!-- fact: AiStack@0bb4d58951 2026-09-26 -->

**Proč to nešlo zachytit.** Na GB10 nejsou CUDA alokace v RSS ani v cgroup `memory.current`. Měřeno na běžícím flux-schnell: 17 GiB na GPU, v cgroup jen 1,7 GiB anon. Kernelový OOM killer, earlyoom i Docker `--memory` proto vybírají oběti špatně. <!-- fact: AiStack@0bb4d58951 2026-09-26 -->

**Co se dělo předtím.** Ruční `make up-director-night` naběhl s flux-schnell v provozu na nulovou rezervu a při zachytávání CUDA grafů zamrazil celý SPARK. Director běžel s util 0,75 (91 GiB) při MemAvailable 96 GiB. <!-- fact: AiStack@0bb4d58951 2026-09-26 -->

**Ochrana (commit 0bb4d58951).**
- **mem-admit** (`scripts/mem-admit.sh`): start jen když MemAvailable ≥ util × total + 12 GiB. Obejití jen vědomě přes `MEM_ADMIT_FORCE=1`. <!-- fact: AiStack@0bb4d58951 2026-09-26 -->
- **spark-oom-guard** (`spark/oom-guard/main.go`): když MemAvailable klesne pod 2 GiB, nebo PSI full ≥ 15 nebo some ≥ 40 drží danou dobu, pošle SIGKILL prvnímu živému cíli. Pořadí začíná `swarm-director`. Kontejner se zabíjí přes Docker API, protože `unless-stopped` ho nevrátí. Fallback je `cgroup.kill`. Když cíl není a tlak trvá 3 minuty, restart přes sysrq, nejvýš jednou za hodinu. <!-- fact: AiStack@0bb4d58951 2026-09-26 -->
- **ochrana služeb**: `OOMScoreAdjust=-1000` pro ssh, docker, containerd a síť. Hardwarový watchdog 60 s jen na skutečný hang kernelu. <!-- fact: AiStack@0bb4d58951 2026-09-26 -->

Nasazeno a ověřeno na SPARKu 2026-09-26 (zpráva commitu). Stress test a sysrq panic test jsou podle README zatím nevyzkoušené. <!-- fact: AiStack@0bb4d58951 2026-09-26 -->

Klíčové místo, kill přes Docker API s fallbackem na cgroup (`spark/oom-guard/main.go`, řádky 706–716):

```go
req, _ := http.NewRequest(http.MethodPost, "http://docker/containers/"+what+"/kill?signal=SIGKILL", nil)
resp, err := docker.Do(req)
if err == nil {
	resp.Body.Close()
	if resp.StatusCode == http.StatusNoContent {
		return t, nil
	}
	err = fmt.Errorf("HTTP %d", resp.StatusCode)
}
cg := "/sys/fs/cgroup/system.slice/docker-" + id + ".scope"
return t + " (cgroup.kill po chybě API: " + err.Error() + ")", cgroupKill(cg)
```
<!-- fact: AiStack@0bb4d58951 2026-09-26 -->
