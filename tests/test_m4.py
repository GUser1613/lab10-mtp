import subprocess


def test_m4_go_service():
    result = subprocess.run(["go", "test", "./..."], cwd="src/tasks/M4/go_service", capture_output=True, text=True)
    assert result.returncode == 0, result.stdout + result.stderr
