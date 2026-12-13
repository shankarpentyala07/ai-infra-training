
import unittest
from agent import execute_tool

class TestAgent(unittest.TestCase):

    def test_authorized_tool(self):
        
        result = execute_tool(
            "get_gpu_utilization",
            {"node_name": "node-01"},
            {"get_pod_status"}
        )

        self.assertEqual(
            result["status"],
            "error"
        )

        self.assertEqual(
            result["error"],
            "permission_denied"
        )

if __name__ == "__main__":
    unittest.main()