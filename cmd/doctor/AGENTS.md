# doctor 진단 명령

[공통 지침](../AGENTS_COMMON.md)을 먼저 확인한다. [명령 등록](doctor.go)과
[레지스트리](register.go)를 기준으로 지원하는 진단을 확인한다.

## 변경 위치

- 개발 환경 확인은 [dev_env.go](dev_env.go), 설정 변경은 [setup.go](setup.go),
  도구 탐지는 [tool_checker.go](tool_checker.go)에서 확인한다.
- 문서 분석은 [godoc.go](godoc.go), 컨테이너 진단은 [container.go](container.go),
  상태 점검은 [health.go](health.go)가 담당한다.
- 성능 측정은 [benchmark.go](benchmark.go), 수집 지표와 외부 도구의 결과 처리는
  [metrics.go](metrics.go) 및 [관련 테스트](metrics_external_test.go)를 대조한다.

## 진단 품질과 안전성

- 의존 진단을 먼저 실행하고 독립적인 검사는 제한된 동시성으로 처리한다.
  각 검사의 취소와 시간 제한, 메모리와 CPU 사용량을 고려한다.
  자원 부족 시 측정을 중단하거나 제한하고 이유를 결과에 남긴다.
- 진단 실패가 다른 항목의 결과를 지우지 않도록 격리한다. 실패와 미측정,
  정상 결과를 구분하고 항목별 오류와 복구 안내를 제공한다.
  결과 형식과 측정 단위는 기존 출력과 일치시킨다.
- 설정 변경은 진단과 구분하고 사용자가 승인한 범위에서만 수행한다.
  수정 전 상태를 보존하고 실패 시 복원과 복원 오류를 처리한다.
- 테스트에서 도구 누락, 네트워크 실패, 자원 부족과 파일 접근 거부를 재현한다.
  [결과 신뢰성 사례](truthfulness_test.go)와 변경 대상의 동작 테스트를 확인한다.
