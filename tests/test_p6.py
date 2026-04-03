from pathlib import Path


def test_p6_report_keys_present():
    text = Path("benchmarks/compare_memory.py").read_text(encoding="utf-8")
    assert "go_rss_mb" in text
    assert "python_rss_mb" in text
