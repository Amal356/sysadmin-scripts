#!/usr/bin/env python3
# Exercice 8: Trouver les 5 plus gros fichiers

import os
import sys

def format_size(size_bytes):
    for unit in ['B', 'KB', 'MB', 'GB', 'TB']:
        if size_bytes < 1024.0:
            return f"{size_bytes:.2f} {unit}"
        size_bytes /= 1024.0
    return f"{size_bytes:.2f} PB"

def find_largest_files(directory, count=5):
    if not os.path.exists(directory):
        print(f"Error: Directory {directory} does not exist")
        return False
    
    print(f"Searching for {count} largest files in: {directory}")
    print("=" * 80)
    
    try:
        # Collect all files with their sizes
        files_with_sizes = []
        
        for root, dirs, files in os.walk(directory):
            for filename in files:
                filepath = os.path.join(root, filename)
                try:
                    size = os.path.getsize(filepath)
                    files_with_sizes.append((filepath, size))
                except (OSError, PermissionError) as e:
                    # Skip files we can't access
                    continue
        
        if not files_with_sizes:
            print("No files found in directory")
            return False
        
        # Sort by size (descending) and get top N
        largest_files = sorted(files_with_sizes, key=lambda x: x[1], reverse=True)[:count]
        
        print(f"\nTop {count} largest files:\n")
        print(f"{'#':<4} {'Size':<15} {'File Path'}")
        print("-" * 80)
        
        for idx, (filepath, size) in enumerate(largest_files, 1):
            # Make path relative to search directory for cleaner output
            try:
                rel_path = os.path.relpath(filepath, directory)
            except ValueError:
                rel_path = filepath
                
            print(f"{idx:<4} {format_size(size):<15} {rel_path}")
        
        # Show summary
        total_size = sum(size for _, size in files_with_sizes)
        largest_total = sum(size for _, size in largest_files)
        percentage = (largest_total / total_size * 100) if total_size > 0 else 0
        
        print("\n" + "=" * 80)
        print(f"Total files scanned: {len(files_with_sizes)}")
        print(f"Total size of all files: {format_size(total_size)}")
        print(f"Size of {count} largest files: {format_size(largest_total)} ({percentage:.1f}%)")
        
        return True
        
    except Exception as e:
        print(f"Error: {e}")
        return False

if __name__ == "__main__":
    directory = sys.argv[1] if len(sys.argv) > 1 else "."
    count = int(sys.argv[2]) if len(sys.argv) > 2 else 5
    
    result = find_largest_files(directory, count)
    sys.exit(0 if result else 1)
