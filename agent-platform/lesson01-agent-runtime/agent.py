import inspect

tool_request = {
    "name": "get_inference_latency",
    "arguments": {
        "model_name": "llama-prod"
    }
}


allowed_tools = {
    "get_pod_status",
    "get_inference_latency"
}

def get_pod_status(pod_name):
    return {
        "pod": pod_name,
        "status": "Running",
        "ready": True
    }

def get_gpu_utilization(node_name):
    return {
        "node": node_name,
        "gpu_utilization": 35
    }

def get_inference_latency(model_name):
    return {
        "model": model_name,
        "p99_ms": 30000,
        "queue_depth": 250
    }

TOOLS = {
    "get_pod_status": get_pod_status,
    "get_gpu_utilization": get_gpu_utilization,
    "get_inference_latency": get_inference_latency
}

def execute_tool(tool_name, arguments, allowed_tools):
    #Validate tool existence
    if tool_name not in TOOLS:
        return {
            "status": "error",
            "error": "tool_not_found"
        }

    #Validate User authorization
    if tool_name not in allowed_tools:
        return {
            "status": "error",
            "error": "permission_denied"
        }

    # Execute the requested tool
    try:
        result = TOOLS[tool_name](**arguments)
    # Handle execution errors
    except Exception as e:
        return {
            "status": "error",
            "error": str(e)
        }

    # Return a structured result
    return {
        "status": "success",
        "result": result
    }

def run_agent(tool_requests,allowed_tools,max_steps=5):
        steps_count = 0
        results = []
        for tool in tool_requests:
            if steps_count == max_steps:
                return results
            steps_count += 1
            results.append(execute_tool(tool,"abc",allowed_tools))
        return results

print(execute_tool("get_gpu_utilization","node-01", allowed_tools))
print(execute_tool("get_pod_status",{"pod_name":"llama-prod-01"}, allowed_tools))
print(execute_tool(
    tool_request["name"],
    tool_request["arguments"],
    allowed_tools
))