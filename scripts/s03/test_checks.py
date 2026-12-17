import unittest

from checks import compare, expected_local_id, project_bytes, check_local_pruning, workspace_writes


class ChecksTest(unittest.TestCase):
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
