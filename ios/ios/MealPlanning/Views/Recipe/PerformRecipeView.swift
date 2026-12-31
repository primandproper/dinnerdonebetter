//
//  PerformRecipeView.swift
//  ios
//
//  Created by Auto on 12/8/25.
//

import DesignSystem
import SwiftProtobuf
import SwiftUI

struct PerformRecipeView: View {
  @Environment(AuthenticationManager.self) private var authManager
  @Environment(EventReporterService.self) private var eventReporterService
  @State private var viewModel: PerformRecipeViewModel?
  @State private var isInstrumentsVesselsExpanded = false
  @State private var isIngredientsExpanded = false
  @State private var checkedIngredients: Set<String> = []
  // Track by ValidInstrument/ValidVessel ID
  @State private var checkedInstrumentsVessels: Set<String> = []
  @State private var scaleFromMealPlan: Float?

  let recipeID: String
  let highlightedStepIDs: Set<String>?
  let prepTaskContext: PrepTaskContext?
  /// Scale from meal plan (e.g. 0.5 for half recipe). nil = use default 1.0.
  let initialScale: Float?
  /// A recipe already in hand, from a file. nil = fetch `recipeID` from the server.
  private let localRecipe: Mealplanning_Recipe?
  /// When set, shows a Close button (for presentation outside a navigation flow).
  private let onClose: (() -> Void)?
  /// Where progress is kept between launches. nil = it lasts as long as the view.
  private let progressURL: URL?
  @State private var confirmStartOver = false
  /// Set when saved progress is old enough that it may be from an earlier batch.
  @State private var staleProgressDate: Date?

  struct PrepTaskContext {
    let prepTaskName: String?
    let recipeName: String?
    let eventName: String?
    let eventTime: Date?
  }

  init(
    recipeID: String, highlightedStepIDs: Set<String>? = nil,
    prepTaskContext: PrepTaskContext? = nil,
    initialScale: Float? = nil
  ) {
    self.recipeID = recipeID
    self.highlightedStepIDs = highlightedStepIDs
    self.prepTaskContext = prepTaskContext
    self.initialScale = initialScale
    self.localRecipe = nil
    self.onClose = nil
    self.progressURL = nil
  }

  init(
    recipe: Mealplanning_Recipe, highlightedStepIDs: Set<String>? = nil,
    initialScale: Float? = nil, progressURL: URL? = nil, onClose: (() -> Void)? = nil
  ) {
    self.recipeID = recipe.id
    self.highlightedStepIDs = highlightedStepIDs
    self.prepTaskContext = nil
    self.initialScale = initialScale
    self.localRecipe = recipe
    self.onClose = onClose
    self.progressURL = progressURL
  }

  var body: some View {
    NavigationStack {
      Group {
        if let viewModel = viewModel {
          DSContentState(
            isLoading: viewModel.isLoading,
            loadingMessage: "Loading recipe...",
            error: viewModel.errorMessage,
            onRetry: {
              eventReporterService.reporter.track(event: "perform_recipe_retry", properties: [:])
              await viewModel.loadRecipe()
            },
            content: {
              if let recipe = viewModel.recipe {
                RecipePerformanceContentView(
                  checkedIngredients: checkedIngredientsBinding,
                  checkedInstrumentsVessels: checkedEquipmentBinding,
                  isInstrumentsVesselsExpanded: $isInstrumentsVesselsExpanded,
                  isIngredientsExpanded: $isIngredientsExpanded,
                  recipe: recipe,
                  viewModel: viewModel,
                  highlightedStepIDs: highlightedStepIDs,
                  prepTaskContext: prepTaskContext,
                  externalScale: externalScaleBinding,
                  showWashHandsStepCard: localRecipe == nil,
                  allowCompletedStepsToggle: progressURL != nil
                )
                .navigationTitle(navigationTitle)
                .navigationBarTitleDisplayMode(.inline)
              } else {
                DSLoadingView("Loading...")
              }
            })
        } else {
          DSInitializingView()
        }
      }
      .toolbar {
        if let onClose {
          ToolbarItem(placement: .cancellationAction) {
            Button("Close", action: onClose)
          }
        }
        if progressURL != nil {
          ToolbarItem(placement: .primaryAction) {
            Button("Start Over") { confirmStartOver = true }
          }
        }
      }
      .confirmationDialog(
        "Clear your progress on this recipe?", isPresented: $confirmStartOver,
        titleVisibility: .visible
      ) {
        Button("Start Over", role: .destructive) { startOver() }
      }
      .alert(
        "Pick up where you left off?",
        isPresented: Binding(
          get: { staleProgressDate != nil }, set: { if !$0 { staleProgressDate = nil } }),
        presenting: staleProgressDate
      ) { _ in
        Button("Continue", role: .cancel) { viewModel.map { save($0.progress) } }
        Button("Start Over", role: .destructive) { startOver() }
      } message: { date in
        Text(
          "You were last cooking this on \(date.formatted(date: .abbreviated, time: .omitted)).")
      }
      .onChange(of: viewModel?.progress) { old, new in
        // The first change is the view model being set up, not something the cook did.
        guard old != nil, let new else { return }
        save(new)
      }
      .onAppear {
        if viewModel == nil {
          if let localRecipe {
            let local = PerformRecipeViewModel(recipe: localRecipe, authManager: authManager)
            restoreProgress(into: local)
            viewModel = local
          } else {
            viewModel = PerformRecipeViewModel(recipeID: recipeID, authManager: authManager)
          }
          eventReporterService.reporter.track(
            event: "perform_recipe_started",
            properties: [
              "recipe_id": recipeID,
              "from_prep_task": prepTaskContext != nil,
            ])
          Task {
            await viewModel?.loadRecipe()
          }
        }
      }
    }
  }

  /// A finished recipe is left alone, so opening it again starts the next batch.
  private func restoreProgress(into local: PerformRecipeViewModel) {
    guard let progressURL, let recipe = local.recipe else { return }
    if let saved = CookingProgress.load(from: progressURL), !saved.isFinished(recipe) {
      local.restore(saved)
      if saved.hasStartedCooking || !saved.checkedIngredients.isEmpty,
        let date = CookingProgress.lastSaved(at: progressURL),
        Date().timeIntervalSince(date) > CookingProgress.staleAfter
      {
        staleProgressDate = date
      }
    }
  }

  private func save(_ progress: CookingProgress) {
    guard let progressURL else { return }
    do {
      try progress.save(to: progressURL)
    } catch {
      print("❌ Failed to save cooking progress: \(error)")
    }
  }

  private func startOver() {
    viewModel?.startOver()
  }

  private var checkedIngredientsBinding: Binding<Set<String>> {
    guard progressURL != nil, let viewModel else { return $checkedIngredients }
    return Binding(
      get: { viewModel.checkedIngredients }, set: { viewModel.checkedIngredients = $0 })
  }

  private var checkedEquipmentBinding: Binding<Set<String>> {
    guard progressURL != nil, let viewModel else { return $checkedInstrumentsVessels }
    return Binding(
      get: { viewModel.checkedEquipmentThisSitting },
      set: { viewModel.checkedEquipmentThisSitting = $0 })
  }

  private var externalScaleBinding: Binding<Float?> {
    if progressURL != nil, let viewModel {
      return Binding(
        get: { viewModel.scale ?? initialScale ?? 1 },
        set: { viewModel.scale = $0 }
      )
    }
    if initialScale != nil {
      return Binding(
        get: { scaleFromMealPlan ?? initialScale },
        set: { scaleFromMealPlan = $0 }
      )
    }
    return .constant(nil)
  }

  private var navigationTitle: String {
    if let context = prepTaskContext {
      var parts: [String] = []

      if let prepTaskName = context.prepTaskName, !prepTaskName.isEmpty {
        parts.append(prepTaskName)
      } else {
        parts.append("Prep Task")
      }

      if let recipeName = context.recipeName, !recipeName.isEmpty {
        parts.append("for \(recipeName)")
      }

      if context.eventName != nil, let eventTime = context.eventTime {
        let formatter = DateFormatter()
        formatter.dateStyle = .none
        formatter.timeStyle = .short
        parts.append("at \(formatter.string(from: eventTime))")
      }

      return parts.joined(separator: " ")
    }

    return "Perform Recipe"
  }
}

// MARK: - Preview

#Preview {
  let authManager = AuthenticationManager()
  authManager.isAuthenticated = true
  authManager.username = "Test User"
  authManager.userID = "user123"
  authManager.accountID = "account123"

  return PerformRecipeView(recipeID: "test-recipe")
    .environment(authManager)
    .environment(EventReporterService())
}
