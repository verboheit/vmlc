import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest


SCRIPT = Path(__file__).resolve().parents[1] / "manage-secrets.sh"


class ManageSecretsTest(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.bin = self.root / "bin"
        self.bin.mkdir()
        self.log = self.root / "calls"
        self.data = self.root / "data"
        self.data.mkdir()
        docker = self.bin / "docker"
        docker.write_text('''#!/bin/bash
printf '%s\\n' "$*" >> "$MOCK_LOG"
if [[ "$1 $2" == "secret inspect" ]]; then
  [[ "$3" == "${EXISTING:-}" ]]
elif [[ "$1 $2" == "secret create" ]]; then
  cat > "$MOCK_DATA/$3"
else
  exit 1
fi
''')
        docker.chmod(0o755)
        self.env = os.environ.copy()
        self.env.update(PATH=f"{self.bin}:{self.env['PATH']}", MOCK_LOG=str(self.log),
                        MOCK_DATA=str(self.data), PREFIX="retreev_prod")
        self.env.pop("EXISTING", None)
        self.input = self.root / "secrets.env"

    def run_script(self, contents, mode):
        self.input.write_text(contents)
        return subprocess.run(["bash", str(SCRIPT), str(self.input), mode],
                              env=self.env, capture_output=True, text=True)

    def calls(self):
        return self.log.read_text() if self.log.exists() else ""

    def test_exact_bytes_and_existing_secret(self):
        pem = self.root / "private key.pem"
        payload = b"-----BEGIN KEY-----\nsecret\x00bytes\n\n"
        pem.write_bytes(payload)
        self.env["EXISTING"] = "retreev_prod_existing"
        result = self.run_script(f"KEY=@file:{pem}\nEXISTING=@file:{pem}\n", "--create-files")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual((self.data / "retreev_prod_key").read_bytes(), payload)
        self.assertFalse((self.data / "retreev_prod_existing").exists())
        self.assertNotIn("secret", result.stdout.lower().replace("secrets", ""))
        self.assertNotIn(str(pem), result.stdout + result.stderr + self.calls())
        self.assertNotIn("secret create retreev_prod_existing", self.calls())

    def test_preview_does_not_call_docker(self):
        pem = self.root / "pem"
        pem.write_bytes(b"x")
        result = self.run_script(f"# comment\n\nKEY=@file:{pem}\n", "--preview-files")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("retreev_prod_key", result.stdout)
        self.assertEqual(self.calls(), "")

    def test_invalid_input_never_calls_docker(self):
        pem = self.root / "pem"
        pem.write_bytes(b"private-value")
        empty = self.root / "empty"
        empty.touch()
        cases = [f"BAD=@file:{empty}", "BAD=@file:relative", "BAD=literal-secret",
                 f"bad=@file:{pem}\nBAD=@file:{pem}", "BAD=@file:/does/not/exist",
                 f"BAD=@file:{self.root}", "NOT AN ASSIGNMENT"]
        for case in cases:
            with self.subTest(case=case):
                result = self.run_script(f"GOOD=@file:{pem}\n{case}\n", "--create-files")
                self.assertNotEqual(result.returncode, 0)
                self.assertEqual(self.calls(), "")
                self.assertNotIn("private-value", result.stdout + result.stderr)
                self.assertNotIn("literal-secret", result.stdout + result.stderr)
                self.assertNotIn(str(pem), result.stdout + result.stderr)

    def rotation_mock(self, missing=False, unused=False, failure=""):
        state = {"secrets": {} if missing else {"old": {"Spec": {"Name": "retreev_prod_key"}}},
                 "services": {}, "calls": [], "payloads": []}
        if not unused and not missing:
            for sid in ("abcdefghijklm123456789012", "abcdefghijkln123456789012"):
                state["services"][sid] = {
                    "ID": sid, "Spec": {"Name": sid + "-name", "TaskTemplate": {"ContainerSpec": {"Secrets": [
                        {"SecretID": "old", "File": {"Name": "mounted-key", "UID": "123", "GID": "456", "Mode": 0o440}},
                        {"SecretID": "other", "File": {"Name": "unrelated", "UID": "0", "GID": "0", "Mode": 0o400}}
                    ]}}}, "UpdateStatus": {"State": "completed"}}
        self.state = self.root / "state.json"
        self.state.write_text(json.dumps(state))
        self.env.update(ROTATION_STATE=str(self.state), ROTATION_FAILURE=failure)
        (self.bin / "docker").write_text('''#!/usr/bin/env python3
import json, os, sys
from pathlib import Path
p = Path(os.environ["ROTATION_STATE"])
s = json.loads(p.read_text())
a = sys.argv[1:]
s["calls"].append(a)
p.write_text(json.dumps(s))
fail = os.environ.get("ROTATION_FAILURE", "")
if fail and (fail == " ".join(a[:2]) or (fail == "second move" and a[:2] == ["service", "update"] and a[4] != "old") or (fail == "recreate" and a[:3] == ["secret", "create", "retreev_prod_key"])):
    print("sensitive-provider-output", file=sys.stderr)
    sys.exit(1)
out = ""
if a[:2] == ["secret", "ls"]:
    assert a[2:] == ["--format", "{{.ID}}"], "require full secret IDs"
    out = "\\n".join(s["secrets"])
elif a[:2] == ["secret", "inspect"]: out = json.dumps([dict(ID=a[2], **s["secrets"][a[2]])])
elif a[:2] == ["service", "ls"]:
    assert a[2:] == ["--format", "{{.Name}}"], "resolve names instead of truncated IDs"
    out = "\\n".join(v["Spec"]["Name"] for v in s["services"].values())
elif a[:2] == ["service", "inspect"]:
    out = json.dumps([next(v for k,v in s["services"].items() if a[2] in (k, v["Spec"]["Name"]))])
elif a[:2] == ["secret", "create"]:
    ident = "id" + str(len(s["calls"]))
    s["secrets"][ident] = {"Spec": {"Name": a[2]}}
    s["payloads"].append(sys.stdin.read())
    out = ident
elif a[:2] == ["secret", "rm"]:
    assert not any(r["SecretID"] == a[2] for v in s["services"].values() for r in v["Spec"]["TaskTemplate"]["ContainerSpec"]["Secrets"]), "removed in-use secret"
    del s["secrets"][a[2]]
elif a[:2] == ["service", "update"]:
    assert a[2] == "--detach=false"
    refs = s["services"][a[-1]]["Spec"]["TaskTemplate"]["ContainerSpec"]["Secrets"]
    if fail == "paused": s["services"][a[-1]]["UpdateStatus"]["State"] = "paused"
    if fail != "lingering": refs[:] = [r for r in refs if r["SecretID"] != a[4]]
    for i, arg in enumerate(a):
        if arg != "--secret-add": continue
        fields = dict(x.split("=", 1) for x in a[i+1].split(","))
        ident = next(k for k,v in s["secrets"].items() if v["Spec"]["Name"] == fields["source"])
        refs.append({"SecretID": ident, "File": {"Name": fields["target"], "UID": fields["uid"], "GID": fields["gid"], "Mode": int(fields["mode"], 8)}})
else: sys.exit(2)
p.write_text(json.dumps(s))
print(out)
''')

    def test_rotation_preserves_mounts_and_orders_deletions(self):
        self.rotation_mock()
        result = self.run_script('KEY="new-private-value"\n', "--update")
        self.assertEqual(result.returncode, 0, result.stderr)
        state = json.loads(self.state.read_text())
        self.assertEqual(state["payloads"], ["new-private-value\n"] * 2)
        self.assertEqual(len(state["secrets"]), 1)
        final_id = next(iter(state["secrets"]))
        for service in state["services"].values():
            refs = service["Spec"]["TaskTemplate"]["ContainerSpec"]["Secrets"]
            self.assertEqual(refs[-1], {"SecretID": final_id, "File": {
                "Name": "mounted-key", "UID": "123", "GID": "456", "Mode": 0o440}})
            self.assertEqual(refs[0]["SecretID"], "other")
        calls = state["calls"]
        self.assertIn(["secret", "ls", "--format", "{{.ID}}"], calls)
        self.assertIn(["service", "ls", "--format", "{{.Name}}"], calls)
        self.assertTrue(all(len(c[-1]) == 25 for c in calls if c[:2] == ["service", "update"]))
        removes = [i for i,c in enumerate(calls) if c[:2] == ["secret", "rm"]]
        updates = [i for i,c in enumerate(calls) if c[:2] == ["service", "update"]]
        self.assertTrue(updates[1] < removes[0] < updates[2] < updates[3] < removes[1])

    def test_rotation_failures_retain_resources_and_sanitize(self):
        for failure in ("secret ls", "secret inspect", "service ls", "service inspect",
                        "secret create", "service update", "secret rm", "second move",
                                                "recreate", "paused", "lingering"):
            with self.subTest(failure=failure):
                self.rotation_mock(failure=failure)
                result = self.run_script("KEY=new-private-value\n", "--update")
                self.assertNotEqual(result.returncode, 0)
                self.assertNotIn("successfully", result.stdout)
                self.assertNotIn("sensitive-provider-output", result.stderr)
                self.assertNotIn("new-private-value", result.stdout + result.stderr)
                self.assertIn("Retain existing", result.stderr)
                state = json.loads(self.state.read_text())
                if failure in ("service update", "service inspect", "service ls", "paused", "lingering"):
                    self.assertFalse(any(c[:2] == ["secret", "rm"] for c in state["calls"]))

    def test_rotation_missing_and_unused(self):
        for missing in (True, False):
            self.rotation_mock(missing=missing, unused=True)
            result = self.run_script("KEY=value\n", "--update")
            self.assertEqual(result.returncode, 0, result.stderr)
            state = json.loads(self.state.read_text())
            self.assertEqual(len(state["secrets"]), 1)
            self.assertEqual(state["payloads"], ["value\n"] * (1 if missing else 2))

    def test_rotation_prevalidates_entire_file(self):
        for invalid in ("KEY=duplicate", "key=duplicate", "BAD=", 'BAD=""',
                        "BAD=   ", "NOT AN ASSIGNMENT", "=value", "BAD-KEY=value"):
            self.rotation_mock()
            result = self.run_script("KEY=private-value\n" + invalid + "\n", "--update")
            self.assertNotEqual(result.returncode, 0)
            self.assertEqual(json.loads(self.state.read_text())["calls"], [])

    def test_rotation_rejects_file_references_before_docker(self):
        for value in ("@file:/private/key", '"@file:/private/key"',
                      "  @file:/private/key", "@file:relative"):
            with self.subTest(value=value):
                self.rotation_mock()
                result = self.run_script("GOOD=value\nKEY=" + value + "\n", "--update")
                self.assertNotEqual(result.returncode, 0)
                self.assertIn("File references are not supported", result.stderr)
                self.assertNotIn("/private/key", result.stdout + result.stderr)
                self.assertEqual(json.loads(self.state.read_text())["calls"], [])

    def test_legacy_value_is_literal_and_has_newline(self):
        result = self.run_script("KEY=@file:/not/a/file\n", "--create")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual((self.data / "retreev_prod_key").read_bytes(), b"@file:/not/a/file\n")


if __name__ == "__main__":
    unittest.main()
