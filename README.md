# Go / Cloud Native SRE Practice

이 프로젝트는 Go 언어로 간단한 웹 서버를 구축하고, Docker와 Kubernetes(Kind)를 활용하여 클라우드 네이티브 환경에서의 최적화 및 안정성 패턴(SRE)을 실습한 기록입니다.

## 🎯 학습 목표 (Achievements)

1.  **Container Optimization**: Multi-stage Build를 통해 이미지 크기 **99% 감소** (1.37GB → ~11MB)
2.  **Orchestration**: 로컬 K8s 환경(Kind) 구축 및 배포 관리
3.  **Self-Healing**: Liveness Probe를 활용한 애플리케이션 자동 복구 검증
4.  **Graceful Shutdown**: 종료 시그널(SIGTERM) 처리를 통한 무중단 배포 구현

---

## 🛠 기술 스택

-   **Language**: Go 1.25.5
-   **Container**: Docker (Multi-stage Build: `golang` -> `scratch`)
-   **Orchestration**: Kubernetes (Kind)

---

## 🚀 실행 가이드

### 1. 로컬 실행 (Go)

```bash
go run server.go
# 접속 확인: http://localhost:8080
```

### 2. Docker 빌드 및 실행

이미지 최적화(Multi-stage build)가 적용되어 있습니다.

```bash
# 빌드
docker build -t go-server:v4 .

# 실행
docker run -d -p 8080:8080 --name my-server go-server:v4
```

### 3. Kubernetes (Kind) 배포

로컬 클러스터에 이미지를 로드하고 배포합니다.

```bash
# 1. 클러스터 생성 (없을 경우)
kind create cluster --name go-sample-cluster

# 2. 이미지 로드 (Kind는 로컬 이미지를 직접 볼 수 없으므로 로드 필요)
kind load docker-image go-server:v4 --name go-sample-cluster

# 3. 배포 적용
kubectl apply -f deployment.yaml -f service.yaml

# 4. 포트 포워딩 (접속 확인용)
kubectl port-forward service/go-server-service 8081:80
```

---

## 🧪 SRE 검증 시나리오

### Scenario A: 자가 치유 (Self-Healing)
**목표**: 서버가 고장 났을 때 K8s가 이를 감지하고 재시작시키는가?

1.  `/boom` 엔드포인트 호출 (서버 상태를 Unhealthy로 변경)
    ```bash
    curl http://localhost:8081/boom
    ```
2.  파드 상태 모니터링
    ```bash
    kubectl get pods -w
    ```
3.  **결과**: `RESTARTS` 카운트가 증가하며 파드가 재시작됨을 확인.

### Scenario B: 우아한 종료 (Graceful Shutdown)
**목표**: 배포 등으로 파드가 삭제될 때, 처리 중인 요청을 끝내고 죽는가?

1.  `/slow` 엔드포인트 호출 (5초 소요)과 동시에 파드 삭제
    ```bash
    curl -v http://localhost:8081/slow & sleep 1; kubectl delete pod -l app=go-server --wait=false
    ```
2.  **결과**: 파드는 `Terminating` 상태가 되지만, 클라이언트는 정상적으로 `200 OK` 응답("Sorry for waiting!")을 받음.

---

## 📂 파일 구조

-   `server.go`: 메인 웹 서버 코드 (최신 버전 - v4)
-   `versions/`: 실습 단계별 서버 코드 아카이브
    -   `server_v1.go`, `server_v2.go`: 기본 웹 서버 (Level 1)
    -   `server_v3.go`: Self-Healing 검증용 (`/boom` 추가 - Level 2)
    -   `server_v4.go`: Graceful Shutdown 구현 (`server.go`와 동일 - Level 3)
-   `Dockerfile`: 멀티 스테이지 빌드 정의
-   `deployment.yaml`: K8s 배포 설정 (Replicas: 3, LivenessProbe 설정)
-   `service.yaml`: K8s 서비스 설정 (ClusterIP)
-   `SRE_Practice_Plan.md`: 전체 실습 계획표
