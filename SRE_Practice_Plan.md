# Go 서버 / 클라우드 네이티브 SRE 연습 계획

이 문서는 Go 웹 서버 개발부터 Docker 최적화, Kubernetes 배포, 그리고 우아한 종료(Graceful Shutdown)까지 단계별로 진행하는 연습 가이드입니다.

---

## 🥉 Level 1: Go와 가벼운 컨테이너 (Build & Optimize)

가장 먼저 Go로 웹 서버를 만들고, 도커 이미지 용량을 극한으로 줄여봅니다.

### Mission 1-1: 웹 서버 작성 (Go)
- [ ] `/` 경로로 접속하면 `"Hello SRE"`를 반환하는 핸들러 작성
- [ ] `/health` 경로로 접속하면 `"OK"`를 반환하는 핸들러 작성
- [ ] `net/http` 패키지 사용

### Mission 1-2: Docker 이미지 빌드 및 최적화
- [ ] 작성한 Go 코드를 위한 `Dockerfile` 작성 및 빌드
- [ ] **Challenge**: Multi-stage Build를 사용하여 최종 이미지 크기 20MB 이하로 줄이기
    - Build Stage: Golang 베이스 이미지 사용 (빌드 수행)
    - Final Stage: `alpine` 또는 `scratch` 이미지 사용 (실행 파일만 복사)
- [ ] **Check**: `docker images` 명령어로 이미지 크기 확인

> **SRE 포인트**: 이미지 크기가 작아야 배포 속도가 빠르고, 공격 표면(보안 취약점)이 줄어듭니다.

---

## 🥈 Level 2: 로컬 K8s에 배포하기 (Orchestration)

만들어진 이미지를 로컬 쿠버네티스 환경(Minikube 또는 Kind)에서 실행합니다.

### 사전 준비
- [ ] 로컬에 Minikube 또는 Kind 설치 및 구동
- [ ] `kubectl` 설정 확인

### Mission 2-1: Manifest 작성 및 배포
- [ ] `deployment.yaml` 작성
    - Replicas: 3
    - Selector 및 Template 정의
- [ ] `service.yaml` 작성
    - Type: ClusterIP 또는 NodePort (로컬 환경에 맞게)
    - Port mapping 설정

### Mission 2-2: Self-Healing 검증
- [ ] **수정**: Go 코드에 10초 후 Panic이 발생하거나 `/health`가 에러(500)를 반환하도록 수정 후 이미지 재빌드 (태그 변경 권장)
- [ ] **설정**: Deployment에 `livenessProbe` 설정 추가 (경로: `/health`)
- [ ] **검증**: 파드가 비정상 상태가 되었을 때 K8s가 자동으로 재시작(Restart) 시키는지 `kubectl get pods -w` 등으로 확인

> **SRE 포인트**: "내가 새벽에 깨지 않아도 시스템이 알아서 복구되는가?"를 검증하는 과정입니다.

---

## 🥇 Level 3: 우아한 종료 (Graceful Shutdown)

배포나 스케일링 다운 시 발생할 수 있는 요청 유실을 방지합니다.

### Mission 3-1: SIGTERM 처리
- [ ] Go 코드에 `os/signal` 패키지를 사용하여 `SIGTERM` 시그널 감지 로직 추가
- [ ] `context`와 `http.Server.Shutdown()`을 사용하여 진행 중인 요청이 완료될 때까지 대기 후 종료하도록 구현
- [ ] **검증**: 부하 테스트 도구(예: hey, k6) 등을 돌리면서 파드를 삭제했을 때 500/502 에러가 발생하는지 확인

> **SRE 포인트**: 배포할 때마다 사용자에게 502 에러가 뜬다면 진정한 무중단 배포가 아닙니다.
