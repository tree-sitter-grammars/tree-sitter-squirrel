import XCTest
import SwiftTreeSitter
import TreeSitterSquirrel

final class TreeSitterSquirrelTests: XCTestCase {
    func testCanLoadGrammar() throws {
        let parser = Parser()
        let language = Language(language: tree_sitter_squirrel())
        XCTAssertNoThrow(try parser.setLanguage(language),
                         "Error loading Squirrel grammar")
    }
}
