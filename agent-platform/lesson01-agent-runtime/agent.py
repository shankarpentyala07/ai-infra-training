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
    if tool_name not in allowed_tools:
        return {
            "status": "error",
            "error": "permission_denied"
        }
    
    #Validate User authorization

    result = {}
    # Execute the requested tool
    try:
        print(tool_name)
        print(get_pod_status(arguments))
        result = tool_name(arguments)
    except:
        return 

    # Handle execution errors

    # Return a structured result
    return {
        "status": "success",
        "result": result
    }





print(execute_tool("get_gpu_utilization","node-01", allowed_tools))
print(execute_tool("get_pod_status","llama-prod-01", allowed_tools))