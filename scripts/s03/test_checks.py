import unittest

from checks import check_pair_fixture, check_spans, compare_s04, live_trees, compare, expected_local_id, project_bytes, check_local_pruning, workspace_writes


class ChecksTest(unittest.TestCase):
    def test_tree_peak_uses_physical_creation_through_removal_and_excludes_snapshot(self):
        def event(kind, path, start, end):
            return dict(Kind=kind, Path=path, Start=start, End=end)
        events = [
            event("snapshot_live", "snapshot", 0, 0),
            event("create", "allocated", 1, 5),
            event("release", "allocated", 6, 8),
            event("create", "second", 7, 9),
            event("release", "second", 10, 11),
            event("snapshot_release", "snapshot", 11, 12),
        ]
        self.assertEqual(live_trees(events, include_snapshot=False), 2)
        self.assertEqual(live_trees(events, include_snapshot=True), 3)
        with self.assertRaises(AssertionError):
            live_trees(events[:-2], include_snapshot=False)

    def test_candidate_ceilings_cover_slots_memory_bytes_and_phases(self):
        phases = dict.fromkeys(["capture", "create", "validation", "gate", "cleanup"], 10)
        reference = [{"peak": 3, "project_bytes": 100, "peak_rss": 100,
                      "times": dict(phases, request=100, queue=10)}] * 6
        candidate = [{"peak": 3, "project_bytes": 101, "peak_rss": (16 << 20) + 126,
                      "times": dict(phases, request=375, queue=116)}] * 6
        measures = compare_s04(reference, candidate, slots=2)
        self.assertEqual(measures["peak"][3:], [2, False])
        self.assertEqual(measures["project_bytes"][3:], [100, False])
        self.assertEqual(measures["peak_rss"][3:], [(16 << 20) + 125, False])
        self.assertEqual(measures["request"][3:], [375, True])
        self.assertEqual(measures["queue"][3:], [115, False])

    def test_s04_requires_phase_coverage_and_serial_validation_when_constrained(self):
        events = [
            dict(Kind="scenario", Start=1, End=6), dict(Kind="scenario", Start=2, End=9),
            dict(Kind="validation", Start=2, End=4), dict(Kind="validation", Start=5, End=6),
        ]
        check_spans(events, workers=2, constrained=True)
        with self.assertRaises(AssertionError):
            check_spans(events, workers=1, constrained=False)
        with self.assertRaises(AssertionError):
            check_spans(events[:3], workers=2, constrained=True)

    def test_fixture_parity_detects_missing_extra_and_changed_samples(self):
        sample = dict(Kind="snapshot", Path="p", Bytes=11, SHA256="a")
        selected = {"p": {"size": 11, "sha256": "a"}}
        check_pair_fixture([sample], selected)
        for events in ([], [sample, sample], [dict(sample, SHA256="b")]):
            with self.assertRaises(AssertionError):
                check_pair_fixture(events, selected)

    def test_subset_identity_frames_names_and_contents(self):
        self.assertEqual(expected_local_id({"a": b"x"}), "e8197eec1ea18962a4f72c2f992a3a779b244cf58feae22a64cba25cbea5ae5b")

    def test_writes_count_native_copy_once_and_exclude_scratch(self):
        self.assertEqual(project_bytes({"snapshot": 100, "create": 200, "scratch": 900}), 300)

    def test_missing_or_duplicate_native_accounting_is_rejected(self):
        creates = [{"Kind": "create", "Path": "a", "Bytes": 11},
                   {"Kind": "create", "Path": "b", "Bytes": 12}]
        release = [{"Kind": "release", "Path": "a"}, {"Kind": "release", "Path": "b"}]
        native = {"Kind": "internal", "Path": "a"}
        self.assertEqual(workspace_writes(creates + release + [native]), (12, 11))
        self.assertEqual(workspace_writes(creates + release + [dict(native, Kind="restore")]), (12, 11))
        with self.assertRaises(AssertionError):
            workspace_writes(creates + release + [native, native])
        with self.assertRaises(AssertionError):
            workspace_writes(creates + release[:1] + [native])

    def test_plain_driver_span_has_no_workspace_probe(self):
        span = [{"Kind": "internal", "Path": "a"}]
        self.assertEqual(workspace_writes(span, instrumented=False), (None, None))
        with self.assertRaises(AssertionError):
            workspace_writes(span, instrumented=True)

    def test_sibling_open_is_rejected_even_without_any_stage_write(self):
        with self.assertRaises(AssertionError):
            check_local_pruning([{"Kind": "local_directory", "Path": "sibling"}])
        with self.assertRaises(AssertionError):
            check_local_pruning([{"Kind": "local_file", "Path": "sibling/file"}])
        check_local_pruning([{"Kind": "local_file", "Path": "services/example/main.go"}])

    def test_median_ceiling_and_peak_ceiling_use_different_reference_statistics(self):
        self.assertEqual(compare([100, 100, 200], [150, 200, 300], 1.5, 100), [100, 200, [50, 100, 100], 250, True])
        self.assertEqual(compare([100, 100, 200], [150, 200, 301], 1.5, 0, peak=True), [200, 301, [50, 100, 101], 300, False])


if __name__ == "__main__":
    unittest.main()
