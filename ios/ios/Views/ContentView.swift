//
//  ContentView.swift
//  ios
//
//  Created by Jeffrey Dorrycott on 12/8/25.
//

import RevenueCat
import RevenueCatUI
import SwiftUI

struct ContentView: View {
  @Environment(AuthenticationManager.self) private var authManager
  @Environment(DeepLinkHandler.self) private var deepLinkHandler
  @Environment(EventReporterService.self) private var eventReporterService
  @State private var showLogin: Bool = true

  // Invitation data from deep link
  @State private var pendingInvitationID: String = ""
  @State private var pendingInvitationToken: String = ""

  // Sheet for logged-in users who tap an invite link
  @State private var showAcceptInvitationSheet: Bool = false

  // Meal plan ID from deep link (Universal Link from email) — when set, present meal plan vote/detail
  @State private var pendingMealPlanID: String?

  // Launch offering for paywall (avoids "default" offering which has no paywall)
  @State private var launchOffering: Offering?

  @State private var showRecipeFilePicker = false
  @State private var fileRecipe: Mealplanning_Recipe?
  @State private var recipeFileError: String?

  var body: some View {
    Group {
      if authManager.isAuthenticated && authManager.passwordChangeRequired {
        // The server refuses every other call until the password is changed, so the form
        // stands in for the whole app.
        NavigationStack {
          ChangePasswordView(isRequired: true)
        }
      } else if authManager.isAuthenticated {
        if RevenueCatConfiguration.isConfigured, let offering = launchOffering {
          HomeView()
            .presentPaywallIfNeeded(
              requiredEntitlementIdentifier: EntitlementService.proEntitlementID,
              offering: offering
            )
        } else if RevenueCatConfiguration.isConfigured {
          HomeView()
            .task { launchOffering = await SubscriptionService.launchOffering() }
        } else {
          HomeView()
        }
      } else if showLogin {
        LoginView(
          showRegister: Binding(
            get: { false },
            set: { _ in showLogin = false }
          ),
          onOpenRecipeFile: { showRecipeFilePicker = true }
        )
      } else {
        RegisterView(
          showLogin: Binding(
            get: { true },
            set: { _ in showLogin = true }
          ),
          invitationID: pendingInvitationID,
          invitationToken: pendingInvitationToken
        )
      }
    }
    .onChange(of: deepLinkHandler.pendingDestination) { _, newDestination in
      handleDeepLink(newDestination)
    }
    .onAppear {
      // Handle any pending deep link on appear
      handleDeepLink(deepLinkHandler.pendingDestination)
    }
    .sheet(
      isPresented: $showAcceptInvitationSheet,
      onDismiss: { clearPendingInvitation() },
      content: {
        AcceptInvitationSheet(
          invitationID: pendingInvitationID,
          invitationToken: pendingInvitationToken,
          onAccepted: {}
        )
        .environment(authManager)
        .environment(eventReporterService)
      }
    )
    .fullScreenCover(
      isPresented: Binding(
        get: { pendingMealPlanID != nil },
        set: { if !$0 { pendingMealPlanID = nil } }
      )
    ) {
      if let id = pendingMealPlanID {
        MealPlanByIDView(mealPlanID: id)
      }
    }
    .fileImporter(isPresented: $showRecipeFilePicker, allowedContentTypes: [.json]) { result in
      switch result {
      case .success(let url): openRecipeFile(url)
      case .failure(let error): recipeFileError = error.localizedDescription
      }
    }
    .onOpenURL { url in
      if url.isFileURL { openRecipeFile(url) }
    }
    .fullScreenCover(
      isPresented: Binding(
        get: { fileRecipe != nil },
        set: { if !$0 { fileRecipe = nil } }
      )
    ) {
      if let recipe = fileRecipe {
        PerformRecipeView(recipe: recipe, onClose: { fileRecipe = nil })
      }
    }
    .alert(
      "Couldn't open recipe",
      isPresented: Binding(
        get: { recipeFileError != nil },
        set: { if !$0 { recipeFileError = nil } }
      )
    ) {
      Button("OK", role: .cancel) {}
    } message: {
      Text(recipeFileError ?? "")
    }
  }

  private func openRecipeFile(_ url: URL) {
    do {
      fileRecipe = try RecipeFile.load(from: url)
    } catch {
      recipeFileError = error.localizedDescription
    }
  }

  private func handleDeepLink(_ destination: DeepLinkDestination?) {
    guard let destination = destination else { return }

    switch destination {
    case .acceptInvitation(let invitationID, let token):
      eventReporterService.reporter.track(
        event: "invitation_deep_link_opened",
        properties: ["invitation_id": invitationID])
      pendingInvitationID = invitationID
      pendingInvitationToken = token
      deepLinkHandler.clearPendingDestination()

      if authManager.isAuthenticated {
        // Logged in: show accept-invitation sheet
        showAcceptInvitationSheet = true
      } else {
        // Not logged in: navigate to registration
        showLogin = false
      }

    case .resetPassword(let token):
      // swiftlint:disable:next todo
      // TODO: Navigate to password reset flow
      print("Password reset token: \(token)")
      deepLinkHandler.clearPendingDestination()

    case .verifyEmail(let token):
      // swiftlint:disable:next todo
      // TODO: Handle email verification
      print("Email verification token: \(token)")
      deepLinkHandler.clearPendingDestination()

    case .openMealPlan(let mealPlanID):
      eventReporterService.reporter.track(
        event: "meal_plan_deep_link_opened",
        properties: ["meal_plan_id": mealPlanID])
      pendingMealPlanID = mealPlanID
      deepLinkHandler.clearPendingDestination()

    case .unknown:
      break
    }
  }

  private func clearPendingInvitation() {
    pendingInvitationID = ""
    pendingInvitationToken = ""
  }
}

#Preview {
  ContentView()
    .environment(EventReporterService())
    .environment(AuthenticationManager())
    .environment(DeepLinkHandler())
}
