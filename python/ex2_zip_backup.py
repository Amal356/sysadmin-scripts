#!/usr/bin/env python3
# Exercice 2: Créer une archive ZIP d'un dossier

import os
import sys
import zipfile

def create_zip_backup(source_dir, output_zip):
    if not os.path.exists(source_dir):
        print(f"Error: Source directory {source_dir} does not exist")
        return False
    
    # Ensure output directory exists
    output_dir = os.path.dirname(output_zip)
    if output_dir and not os.path.exists(output_dir):
        os.makedirs(output_dir)
    
    print(f"Creating ZIP archive of {source_dir}")
    print(f"Output: {output_zip}")
    
    try:
        with zipfile.ZipFile(output_zip, 'w', zipfile.ZIP_DEFLATED) as zipf:
            file_count = 0
            for root, dirs, files in os.walk(source_dir):
                for file in files:
                    file_path = os.path.join(root, file)
                    arcname = os.path.relpath(file_path, source_dir)
                    zipf.write(file_path, arcname)
                    file_count += 1
                    print(f"Added: {arcname}")
        
        zip_size = os.path.getsize(output_zip)
        print(f"\nArchive created successfully!")
        print(f"Files archived: {file_count}")
        print(f"Archive size: {zip_size / 1024:.2f} KB")
        return True
        
    except Exception as e:
        print(f"Error creating archive: {e}")
        return False

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: python ex2_zip_backup.py <source_directory> [output_zip]")
        print("Example: python ex2_zip_backup.py /etc /tmp/backup.zip")
        sys.exit(1)
    
    source = sys.argv[1]
    output = sys.argv[2] if len(sys.argv) > 2 else "/tmp/backup.zip"
    
    create_zip_backup(source, output)
