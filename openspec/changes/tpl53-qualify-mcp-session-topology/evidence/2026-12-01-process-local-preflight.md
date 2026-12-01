# TPL-53 offline preflight verification, 1 December 2026

The review began at template commit `fa518b2ba5facceb162a092d69adcc7ea42d08f0`. Its serialized validator accepted a UDP Service targeting the MCP container's TCP port. The default valid render produced SHA-256 `a844757301aedd92db85ef8537aeb3c916089eaf4b9540d505a5cacf6d597db8`.

The process-local profile now requires typed nonempty scalar fields and an HPA mapping. Every Service target must resolve to a container port using the same transport. Omitted transport defaults to TCP. Preflight requires a TCP route to the HTTP listener on the literal `MCP_PORT` or its application default of 8080. An environment reference that could change that binding requires an explicit port for offline validation. The fixture also accepts a literal 9090 override and a separate UDP Service port alongside the MCP route.

The regressions exercise the public render and file-validation commands using synthetic YAML. They cover invalid profile values, named and numeric targets, mismatched transports, a UDP declaration on both sides of the TCP listener, missing or indirect bindings, a missing required route, and retention of previous output bytes after a rejected render.

```sh
python -m pytest -q tests/test_render_k8s_profile.py tests/regression/test_process_local_service_ports.py tests/regression/test_process_local_service_protocol.py
```

The focused suite passed 12 tests on Python 3.12.10 with PyYAML 6.0.3 and pytest 8.4.2. This receipt qualifies the offline process-local render and preflight in task 1.2. The live restart, reinitialization, principal isolation and revocation drills in tasks 1.3 and 2.1 remain open.
