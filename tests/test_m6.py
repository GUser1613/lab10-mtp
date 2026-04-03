from pathlib import Path


def test_m6_benchmarks_instructions_present():
    text = Path("benchmarks/README.md").read_text(encoding="utf-8")
    assert "wrk" in text
    assert "ab" in text
