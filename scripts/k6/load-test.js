import http from "k6/http";
import { check, sleep } from "k6";
import { randomString } from "https://jslib.k6.io/k6-utils/1.2.0/index.js";

// Configuration
export const options = {
  stages: [
    { duration: "1m", target: 200 }, // Ramp up to 20 users
    { duration: "3m", target: 300 }, // Stay at 50 users for 3m
    { duration: "1m", target: 0 }, // Ramp down to 0
  ],
  thresholds: {
    http_req_duration: ["p(95)<1000"], // 95% of requests should be below 1000ms
    http_req_failed: ["rate<0.05"], // Error rate should be less than 5%
  },
};

const FASTAPI_URL = __ENV.FASTAPI_URL || "http://fastapi-app:8000";
const FIBER_URL = __ENV.FIBER_URL || "http://fiber-app:8080";

export default function () {
  // Scenario 1: Create Task (FastAPI)
  const taskTitle = `Task ${randomString(8)}`;
  const createPayload = JSON.stringify({
    title: taskTitle,
    description: "Created by k6 load test",
  });

  const createRes = http.post(`${FASTAPI_URL}/api/tasks/`, createPayload, {
    headers: { "Content-Type": "application/json" },
    tags: { name: "create_task" },
  });

  check(createRes, {
    "create task status is 201": (r) => r.status === 201,
  });

  if (createRes.status === 201) {
    const taskId = createRes.json("id");

    // Scenario 2: Read Task (Fiber - Cached)
    const readRes = http.get(`${FIBER_URL}/api/tasks/${taskId}`, {
      tags: { name: "read_task" },
    });
    check(readRes, {
      "read task status is 200": (r) => r.status === 200,
    });

    // Scenario 3: Complete Task (Fiber -> FastAPI)
    // Randomly decide to complete some tasks
    if (Math.random() > 0.5) {
      const completeRes = http.post(
        `${FIBER_URL}/api/tasks/${taskId}/complete`,
        null,
        {
          tags: { name: "complete_task" },
        },
      );
      check(completeRes, {
        "complete task status is 200": (r) => r.status === 200,
      });
    }
  }

  // Scenario 4: List Tasks (FastAPI - Cached)
  const listRes = http.get(`${FASTAPI_URL}/api/tasks/`, {
    tags: { name: "list_tasks" },
  });
  check(listRes, {
    "list tasks status is 200": (r) => r.status === 200,
  });

  sleep(1);
}
