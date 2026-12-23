#!/usr/bin/env python3
"""
Integration test runner for Bhukkad backend.
Runs the complete test suite including API tests, edge cases, and performance tests.
"""

import os
import sys
import json
import time
import subprocess
import argparse
from datetime import datetime

def run_command(cmd, cwd=None, env=None, timeout=300):
    """Run a command and return (success, output)"""
    try:
        result = subprocess.run(
            cmd, shell=True, cwd=cwd, env=env,
            capture_output=True, text=True, timeout=timeout
        )
        return result.returncode == 0, result.stdout, result.stderr
    except subprocess.TimeoutExpired:
        return False, "", f"Command timed out after {timeout}s"

def seed_test_data():
    """Run the test data seeding script"""
    print("🌱 Seeding test data...")
    success, out, err = run_command(
        "python3 scripts/seed_test_data.py",
        cwd=os.path.dirname(os.path.abspath(__file__))
    )
    if success:
        print("✅ Test data seeded successfully")
    else:
        print(f"❌ Test data seeding failed: {err}")
    return success

def run_unit_tests(verbose=False):
    """Run Go unit tests"""
    print("🧪 Running unit tests...")
    cmd = "go test ./... -short -count=1"
    if verbose:
        cmd += " -v"
    
    success, out, err = run_command(cmd, timeout=600)
    if success:
        print("✅ Unit tests passed")
    else:
        print(f"❌ Unit tests failed: {err}")
    return success

def run_integration_tests(test_file=None, verbose=False):
    """Run integration tests"""
    print("🔬 Running integration tests...")
    
    # Check if Docker is available
    success, out, err = run_command("docker ps", timeout=30)
    if not success:
        print("⚠️  Docker not available, skipping integration tests")
        return True
    
    # Run integration tests
    cmd = "go test -tags=integration ./tests/integration/... -v -count=1"
    if test_file:
        cmd = f"go test -tags=integration ./tests/integration/... -run {test_file} -v -count=1"
    
    success, out, err = run_command(cmd, timeout=600)
    if success:
        print("✅ Integration tests passed")
    else:
        print(f"❌ Integration tests failed: {err}")
    return success

def run_postman_tests(collection=None, filter=None):
    """Run Postman collection tests"""
    print("📮 Running Postman collection tests...")
    
    cmd = "python3 scripts/run_collection.py"
    if collection:
        cmd += f" {collection}"
    if filter:
        cmd += f" {filter}"
    
    success, out, err = run_command(cmd, timeout=600)
    if success:
        print("✅ Postman tests completed")
        # Parse results
        if os.path.exists("/tmp/enhanced_results.json"):
            with open("/tmp/enhanced_results.json") as f:
                results = json.load(f)
                total = len(results)
                success_count = sum(1 for r in results if 200 <= r.get('status', 0) < 300)
                client_err = sum(1 for r in results if 400 <= r.get('status', 0) < 500)
                server_err = sum(1 for r in results if 500 <= r.get('status', 0) < 600)
                print(f"  Results: {total} total, {success_count} OK, {client_err} 4xx, {server_err} 5xx")
    else:
        print(f"❌ Postman tests failed: {err}")
    return success

def run_load_test(duration=60, rate=10):
    """Run a simple load test"""
    print(f"⚡ Running load test for {duration}s at {rate} req/s...")
    
    # Use hey or similar load testing tool if available
    success, out, err = run_command("which hey", timeout=10)
    if not success:
        print("⚠️  'hey' not installed, skipping load test")
        return True
    
    # Run load test against health endpoint
    cmd = f"hey -z {duration}s -q {rate} -m GET http://localhost:8090/api/v1/health"
    success, out, err = run_command(cmd, timeout=duration + 30)
    if success:
        print("✅ Load test completed")
        print(out)
    else:
        print(f"❌ Load test failed: {err}")
    return success

def check_services_health():
    """Check if all services are healthy"""
    print("🏥 Checking service health...")
    
    services = [
        ("Gateway", "http://localhost:8090/api/v1/health"),
        ("Auth", "http://localhost:8080/api/v1/health"),
        ("Identity", "http://localhost:8081/api/v1/health"),
        ("Catalog", "http://localhost:8082/api/v1/health"),
        ("Commerce", "http://localhost:8083/api/v1/health"),
        ("Admin", "http://localhost:8084/api/v1/health"),
        ("Notification", "http://localhost:8085/api/v1/health"),
        ("Tenant", "http://localhost:8086/api/v1/health"),
        ("Engagement", "http://localhost:8104/api/v1/health"),
    ]
    
    import requests
    all_healthy = True
    for name, url in services:
        try:
            resp = requests.get(url, timeout=5)
            if resp.status_code == 200:
                print(f"  ✅ {name}: Healthy")
            else:
                print(f"  ❌ {name}: Unhealthy (status {resp.status_code})")
                all_healthy = False
        except Exception as e:
            print(f"  ❌ {name}: Unreachable ({e})")
            all_healthy = False
    
    return all_healthy

def main():
    parser = argparse.ArgumentParser(description="Bhukkad Integration Test Runner")
    parser.add_argument("--seed", action="store_true", help="Seed test data before tests")
    parser.add_argument("--unit", action="store_true", help="Run unit tests")
    parser.add_argument("--integration", action="store_true", help="Run integration tests")
    parser.add_argument("--postman", action="store_true", help="Run Postman collection tests")
    parser.add_argument("--load", action="store_true", help="Run load test")
    parser.add_argument("--health", action="store_true", help="Check service health")
    parser.add_argument("--all", action="store_true", help="Run all tests")
    parser.add_argument("--collection", help="Postman collection file")
    parser.add_argument("--filter", help="Filter for Postman tests")
    parser.add_argument("--verbose", "-v", action="store_true", help="Verbose output")
    parser.add_argument("--skip-seed", action="store_true", help="Skip test data seeding")
    
    args = parser.parse_args()
    
    if not any([args.seed, args.unit, args.integration, args.postman, args.load, args.health, args.all]):
        args.all = True
    
    print(f"🚀 Bhukkad Integration Test Runner - {datetime.now().isoformat()}")
    print("=" * 60)
    
    overall_success = True
    
    if args.seed or args.all:
        if not args.skip_seed:
            overall_success &= seed_test_data()
    
    if args.health or args.all:
        overall_success &= check_services_health()
    
    if args.unit or args.all:
        overall_success &= run_unit_tests(args.verbose)
    
    if args.integration or args.all:
        overall_success &= run_integration_tests(verbose=args.verbose)
    
    if args.postman or args.all:
        overall_success &= run_postman_tests(args.collection, args.filter)
    
    if args.load or args.all:
        overall_success &= run_load_test()
    
    print("\n" + "=" * 60)
    if overall_success:
        print("✅ All tests passed!")
        sys.exit(0)
    else:
        print("❌ Some tests failed!")
        sys.exit(1)

if __name__ == "__main__":
    main()
