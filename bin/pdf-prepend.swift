// Usage: swift bin/pdf-prepend.swift <first.pdf> <book.pdf> <out.pdf>
// Puts all pages of first.pdf in front of book.pdf, keeping text and links.
import Foundation
import PDFKit
let a = CommandLine.arguments
guard a.count == 4, let first = PDFDocument(url: URL(fileURLWithPath: a[1])),
      let book = PDFDocument(url: URL(fileURLWithPath: a[2])) else {
  FileHandle.standardError.write("usage: pdf-prepend.swift first.pdf book.pdf out.pdf\n".data(using: .utf8)!); exit(1)
}
for i in (0..<first.pageCount).reversed() { if let p = first.page(at: i) { book.insert(p, at: 0) } }
guard book.write(to: URL(fileURLWithPath: a[3])) else { exit(1) }
print("\(book.pageCount) pages")
