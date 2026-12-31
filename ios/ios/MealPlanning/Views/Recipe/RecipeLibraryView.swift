//
//  RecipeLibraryView.swift
//  ios
//

import DesignSystem
import SwiftUI

/// The recipe files on this device. Needs no account and no server.
struct RecipeLibraryView: View {
  @Bindable var library: RecipeLibrary
  @State private var showFilePicker = false

  var body: some View {
    NavigationStack {
      List {
        ForEach(library.entries) { entry in
          Button {
            library.open(entry.recipe)
          } label: {
            VStack(alignment: .leading, spacing: DSTheme.Spacing.xs) {
              Text(entry.recipe.name.isEmpty ? "Unnamed Recipe" : entry.recipe.name)
                .font(DSTheme.Typography.body)
                .foregroundColor(DSTheme.Colors.textPrimary)
              if !entry.recipe.description_p.isEmpty {
                Text(entry.recipe.description_p)
                  .font(DSTheme.Typography.caption)
                  .foregroundColor(DSTheme.Colors.textSecondary)
              }
            }
          }
        }
      }
      .overlay {
        if library.entries.isEmpty {
          ContentUnavailableView(
            "No recipes yet", systemImage: "book.closed",
            description: Text("Add a recipe file to cook from it."))
        }
      }
      .navigationTitle("My Recipes")
      .toolbar {
        ToolbarItem(placement: .cancellationAction) {
          Button("Close") { library.isPresented = false }
        }
        ToolbarItem(placement: .primaryAction) {
          Button("Add", systemImage: "plus") { showFilePicker = true }
        }
      }
    }
    .onAppear { library.reload() }
    .fileImporter(isPresented: $showFilePicker, allowedContentTypes: [.json]) { result in
      switch result {
      case .success(let url): library.add(contentsOf: url)
      case .failure(let error): library.errorMessage = error.localizedDescription
      }
    }
    .fullScreenCover(
      isPresented: Binding(
        get: { library.openRecipe != nil },
        set: { if !$0 { library.closeRecipe() } }
      )
    ) {
      if let recipe = library.openRecipe {
        PerformRecipeView(
          recipe: recipe, progressURL: library.progressURL(for: recipe),
          onClose: { library.closeRecipe() }
        )
        .id(recipe.id)
      }
    }
    .alert(
      "Couldn't open recipe",
      isPresented: Binding(
        get: { library.errorMessage != nil },
        set: { if !$0 { library.errorMessage = nil } }
      )
    ) {
      Button("OK", role: .cancel) {}
    } message: {
      Text(library.errorMessage ?? "")
    }
  }
}
