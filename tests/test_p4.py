import pytest


def test_p4_format_message():
    import subprocess
    result = subprocess.run(["go", "test", "./..."], cwd="src/tasks/P4/go_ws", capture_output=True, text=True)
    assert result.returncode == 0, result.stdout + result.stderr
