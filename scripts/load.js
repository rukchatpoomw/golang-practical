import http from 'k6/http';
import { check, sleep, group } from 'k6';

export const options = {
  scenarios: {
    single_reqs: {
      executor: 'constant-vus',
      vus: 10,
      duration: '30s',
      exec: 'single_test',
    },
    batch_reqs: {
      executor: 'constant-vus',
      vus: 5,
      duration: '30s',
      exec: 'batch_test',
      startTime: '30s', // run after single scenario
    },
  },
  thresholds: {
    // Single: P95 < 300ms, Error rate < 5%
    'http_req_duration{scenario:single_reqs}': ['p(95)<300'],
    'http_req_failed{scenario:single_reqs}': ['rate<0.05'],
    // Batch: P95 < 800ms, Error rate < 5%
    'http_req_duration{scenario:batch_reqs}': ['p(95)<800'],
    'http_req_failed{scenario:batch_reqs}': ['rate<0.05'],
  },
};

const BASE_URL = 'http://localhost:8080';

// Pick a random user ID between 1 and 30
function getRandomUserId() {
  return Math.floor(Math.random() * 30) + 1;
}

export function single_test() {
  const userId = getRandomUserId();
  const res = http.get(`${BASE_URL}/recommendations/${userId}`);
  
  check(res, {
    'status is 200': (r) => r.status === 200,
    'has recommendations': (r) => JSON.parse(r.body).recommendations !== undefined,
  });
  
  sleep(1);
}

export function batch_test() {
  const url = `${BASE_URL}/recommendations/batch`;
  const userIDs = [
      getRandomUserId(),
      getRandomUserId(),
      getRandomUserId(),
      getRandomUserId(),
      getRandomUserId(),
    ]
  const payload = JSON.stringify({
    user_ids: userIDs,
  });

  const params = {
    headers: {
      'Content-Type': 'application/json',
    },
  };

  const res = http.post(url, payload, params);
  check(res, {
    'status is 200': (r) => r.status === 200,
    'has items': (r) => JSON.parse(r.body).length > 0,
  });

  sleep(2);
}
