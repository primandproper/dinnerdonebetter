//
//  RecipeLibrary.swift
//  ios
//
//  The recipe files kept on this device. They live in the app's Documents folder, which
//  the Files app shows, so adding or removing a recipe there is all there is to managing it.
//

import Foundation
import SwiftProtobuf

@Observable
@MainActor
final class RecipeLibrary {
  struct Entry: Identifiable {
    let url: URL
    let recipe: Mealplanning_Recipe
    var id: String { url.lastPathComponent }
  }

  private(set) var entries: [Entry] = []
  private(set) var openRecipe: Mealplanning_Recipe?
  var isPresented = false
  var errorMessage: String?

  private let folder: URL
  private let progressFolder: URL
  private let defaults: UserDefaults
  private static let openRecipeKey = "openRecipeFileID"

  init(
    folder: URL = .documentsDirectory,
    progressFolder: URL = .applicationSupportDirectory.appending(path: "CookingProgress"),
    defaults: UserDefaults = .standard
  ) {
    self.folder = folder
    self.progressFolder = progressFolder
    self.defaults = defaults
  }

  /// Files that are not recipes are left out: the folder belongs to the user.
  func reload() {
    let files =
      (try? FileManager.default.contentsOfDirectory(at: folder, includingPropertiesForKeys: nil))
      ?? []
    entries =
      files
      .filter { $0.pathExtension.lowercased() == "json" }
      .compactMap { url in
        (try? RecipeFile.load(from: url)).map { Entry(url: url, recipe: $0) }
      }
      .sorted { $0.recipe.name.localizedStandardCompare($1.recipe.name) == .orderedAscending }
  }

  /// Returns to whatever was being cooked when the app was last closed, unless it was finished.
  func resume() {
    guard openRecipe == nil, let id = defaults.string(forKey: Self.openRecipeKey) else { return }
    reload()
    guard let recipe = entries.first(where: { $0.recipe.id == id })?.recipe,
      CookingProgress.load(from: progressURL(for: recipe))?.isFinished(recipe) != true
    else { return }
    open(recipe)
  }

  func open(_ recipe: Mealplanning_Recipe) {
    openRecipe = recipe
    isPresented = true
    defaults.set(recipe.id, forKey: Self.openRecipeKey)
  }

  func closeRecipe() {
    openRecipe = nil
    defaults.removeObject(forKey: Self.openRecipeKey)
  }

  /// Keeps a copy of the file, replacing an earlier version of the same recipe, and opens it.
  func add(contentsOf url: URL) {
    isPresented = true
    do {
      let recipe = try RecipeFile.load(from: url)
      reload()
      if url.deletingLastPathComponent().standardizedFileURL != folder.standardizedFileURL {
        let destination =
          entries.first { $0.recipe.id == recipe.id }?.url
          ?? folder.appending(path: Self.fileName(for: recipe.id))
        try recipe.jsonUTF8Data().write(to: destination, options: .atomic)
        reload()
      }
      open(recipe)
    } catch {
      errorMessage = error.localizedDescription
    }
  }

  func progressURL(for recipe: Mealplanning_Recipe) -> URL {
    progressFolder.appending(path: Self.fileName(for: recipe.id))
  }

  /// IDs come from files, so they can't be trusted as path components.
  private static func fileName(for id: String) -> String {
    let allowed = CharacterSet.alphanumerics.union(CharacterSet(charactersIn: "-_"))
    return (id.addingPercentEncoding(withAllowedCharacters: allowed) ?? "recipe") + ".json"
  }
}
