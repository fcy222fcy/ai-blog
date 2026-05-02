from docx import Document
import glob

# 查找docx文件
docx_files = glob.glob('*.docx')
print(f"Found files: {docx_files}")

if docx_files:
    doc = Document(docx_files[0])
    
    with open('reference_structure.txt', 'w', encoding='utf-8') as f:
        for para in doc.paragraphs:
            if para.text.strip():
                f.write(para.text + '\n')
    
    print("Done! Content saved to reference_structure.txt")
else:
    print("No docx files found")
