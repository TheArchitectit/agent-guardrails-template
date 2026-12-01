"""Regression for TPL-53 Service protocol/target binding consistency."""

from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

import yaml


ROOT = Path(__file__).resolve().parents[2]
SCRIPT = ROOT / "scripts/render_k8s_profile.py"
TEMPLATE = ROOT / "mcp-server/deploy/k8s-deployment.yaml"
PROFILE = ROOT / "mcp-server/deploy/profiles/process-local-single-instance.yaml"


class ProcessLocalServiceProtocolRegression(unittest.TestCase):
    def test_cli_requires_a_provable_route_to_the_http_listener(self):
        with tempfile.TemporaryDirectory() as temporary:
            directory = Path(temporary)
            output = directory / "rendered.yaml"
            fixture = directory / "input.yaml"
            command = [sys.executable, str(SCRIPT), "--profile", str(PROFILE)]
            subprocess.run(command + ["--template", str(TEMPLATE), "--output", str(output)],
                           check=True, capture_output=True)
            original = output.read_bytes()
            for case in ("default", "default-unrouted", "valueFrom", "envFrom", "out-of-range", "both-udp"):
                with self.subTest(case=case):
                    docs = list(yaml.safe_load_all(original))
                    pod = next(doc for doc in docs if doc["kind"] == "Deployment")
                    container = pod["spec"]["template"]["spec"]["containers"][0]
                    service = next(doc for doc in docs if doc["kind"] == "Service")
                    env = next(item for item in container["env"] if item["name"] == "MCP_PORT")
                    if case in ("default", "default-unrouted", "envFrom"):
                        container["env"].remove(env)
                    if case == "default-unrouted":
                        service["spec"]["ports"] = [port for port in service["spec"]["ports"] if port["name"] != "mcp"]
                    elif case == "valueFrom":
                        del env["value"]
                        env["valueFrom"] = {"configMapKeyRef": {"name": "fixture", "key": "port"}}
                    elif case == "envFrom":
                        container["envFrom"] = [{"configMapRef": {"name": "fixture"}}]
                    elif case == "out-of-range":
                        env["value"] = "65536"
                    elif case == "both-udp":
                        next(port for port in container["ports"] if port["name"] == "mcp")["protocol"] = "UDP"
                        next(port for port in service["spec"]["ports"] if port["name"] == "mcp")["protocol"] = "UDP"
                    fixture.write_text(yaml.safe_dump_all(docs), encoding="utf-8")
                    if case == "default":
                        subprocess.run(command + ["--validate", str(fixture)], check=True, capture_output=True)
                        continue
                    for args in (["--validate", str(fixture)], ["--template", str(fixture), "--output", str(output)]):
                        result = subprocess.run(command + args, capture_output=True, text=True)
                        self.assertEqual(result.returncode, 2, result.stderr)
                        self.assertIn("preflight FAIL", result.stderr)
                        self.assertEqual(output.read_bytes(), original)

    def test_cli_rejects_mcp_protocol_conflicts_and_preserves_output(self):
        with tempfile.TemporaryDirectory() as temporary:
            directory = Path(temporary)
            output = directory / "rendered.yaml"
            command = [sys.executable, str(SCRIPT), "--profile", str(PROFILE)]
            subprocess.run(command + ["--template", str(TEMPLATE), "--output", str(output)],
                           check=True, capture_output=True)
            previous = output.read_bytes()
            documents = list(yaml.safe_load_all(previous))
            deployment = next(doc for doc in documents if doc["kind"] == "Deployment")
            service = next(doc for doc in documents if doc["kind"] == "Service")
            container = deployment["spec"]["template"]["spec"]["containers"][0]
            container["ports"].append({"name": "events", "containerPort": 9999, "protocol": "UDP"})

            # Omitted Service protocol means TCP and must keep the MCP route valid.
            service["spec"]["ports"][0].pop("protocol")
            valid_default = directory / "valid-default.yaml"
            valid_default.write_text(yaml.safe_dump_all(documents), encoding="utf-8")
            result = subprocess.run(command + ["--validate", str(valid_default)], capture_output=True, text=True)
            self.assertEqual(result.returncode, 0, result.stdout + result.stderr)

            # An unrelated UDP route is valid alongside the original TCP MCP route.
            service["spec"]["ports"].append({"name": "events", "port": 9999, "targetPort": "events", "protocol": "UDP"})
            valid_udp = directory / "valid-events.yaml"
            valid_udp.write_text(yaml.safe_dump_all(documents), encoding="utf-8")
            result = subprocess.run(command + ["--validate", str(valid_udp)], capture_output=True, text=True)
            self.assertEqual(result.returncode, 0, result.stdout + result.stderr)

            # Both named and numeric MCP targets fail through both public entry points.
            for target in ("mcp", 8080):
                with self.subTest(target=target):
                    broken = list(yaml.safe_load_all(valid_udp.read_bytes()))
                    broken_service = next(doc for doc in broken if doc["kind"] == "Service")
                    broken_service["spec"]["ports"][0]["protocol"] = "UDP"
                    broken_service["spec"]["ports"][0]["targetPort"] = target
                    invalid = directory / f"udp-{target}.yaml"
                    invalid.write_text(yaml.safe_dump_all(broken), encoding="utf-8")
                    for arguments in (("--validate", str(invalid)), ("--template", str(invalid), "--output", str(output))):
                        result = subprocess.run(command + list(arguments), capture_output=True, text=True)
                        self.assertEqual(result.returncode, 2, result.stdout + result.stderr)
                        self.assertEqual(output.read_bytes(), previous)

            # A literal MCP_PORT override requires a matching TCP route.
            overridden = list(yaml.safe_load_all(previous))
            overridden_deployment = next(doc for doc in overridden if doc["kind"] == "Deployment")
            overridden_service = next(doc for doc in overridden if doc["kind"] == "Service")
            overridden_container = overridden_deployment["spec"]["template"]["spec"]["containers"][0]
            next(item for item in overridden_container["env"] if item["name"] == "MCP_PORT")["value"] = "9090"
            overridden_container["ports"][0]["containerPort"] = 9090
            overridden_service["spec"]["ports"][0]["port"] = 9090
            overridden_service["spec"]["ports"][0]["targetPort"] = "mcp"
            valid_override = directory / "valid-override.yaml"
            valid_override.write_text(yaml.safe_dump_all(overridden), encoding="utf-8")
            result = subprocess.run(command + ["--validate", str(valid_override)], capture_output=True, text=True)
            self.assertEqual(result.returncode, 0, result.stdout + result.stderr)


if __name__ == "__main__":
    unittest.main()
