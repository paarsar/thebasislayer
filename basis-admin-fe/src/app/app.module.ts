import { NgModule } from '@angular/core';
import { BrowserModule } from '@angular/platform-browser';
import { HttpClientModule } from '@angular/common/http';
import { FormsModule, ReactiveFormsModule } from '@angular/forms';

import { AppRoutingModule } from './app-routing.module';
import { AppComponent } from './app.component';
import { LoginComponent } from './features/auth/login/login.component';
import { LayoutComponent } from './layout/layout/layout.component';
import { SidebarComponent } from './layout/sidebar/sidebar.component';
import { BasisDashboardComponent } from './features/basis/dashboard/dashboard.component';
import { MerchantDashboardComponent } from './features/merchant/dashboard/dashboard.component';
import { MerchantListComponent } from './features/basis/merchants/merchant-list/merchant-list.component';
import { MerchantFormComponent } from './features/basis/merchants/merchant-form/merchant-form.component';

@NgModule({
  declarations: [
    AppComponent,
    LoginComponent,
    LayoutComponent,
    SidebarComponent,
    BasisDashboardComponent,
    MerchantDashboardComponent,
    MerchantListComponent,
    MerchantFormComponent
  ],
  imports: [
    BrowserModule,
    AppRoutingModule,
    HttpClientModule,
    FormsModule,
    ReactiveFormsModule
  ],
  providers: [],
  bootstrap: [AppComponent]
})
export class AppModule { }
