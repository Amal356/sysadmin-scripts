#!/usr/bin/env python3
# Exercice 3: Vérifier la disponibilité d'un site web

import sys
import urllib.request
import urllib.error

def check_website(url):
    if not url.startswith(('http://', 'https://')):
        url = 'https://' + url
    
    print(f"Checking website: {url}")
    
    try:
        req = urllib.request.Request(url, headers={'User-Agent': 'Mozilla/5.0'})
        with urllib.request.urlopen(req, timeout=10) as response:
            status_code = response.getcode()
            
            if status_code == 200:
                print(f"✓ SUCCESS: Website is accessible (HTTP {status_code})")
                print(f"  Response time: OK")
                return True
            else:
                print(f"⚠ WARNING: Website returned HTTP {status_code}")
                return False
                
    except urllib.error.HTTPError as e:
        print(f"✗ ERROR: HTTP Error {e.code} - {e.reason}")
        return False
    except urllib.error.URLError as e:
        print(f"✗ ERROR: Cannot reach website - {e.reason}")
        return False
    except Exception as e:
        print(f"✗ ERROR: {e}")
        return False

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: python ex3_check_website.py <url>")
        print("Example: python ex3_check_website.py https://example.com")
        sys.exit(1)
    
    website_url = sys.argv[1]
    result = check_website(website_url)
    sys.exit(0 if result else 1)
