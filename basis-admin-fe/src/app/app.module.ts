import { NgModule } from '@angular/core';
import { BrowserModule } from '@angular/platform-browser';
import { HttpClientModule, HTTP_INTERCEPTORS } from '@angular/common/http';
import { FormsModule, ReactiveFormsModule } from '@angular/forms';
import { ImageCropperModule } from 'ngx-image-cropper';

import { AppRoutingModule } from './app-routing.module';
import { AppComponent } from './app.component';
import { LoginComponent } from './features/auth/login/login.component';
import { LayoutComponent } from './layout/layout/layout.component';
import { SidebarComponent } from './layout/sidebar/sidebar.component';
import { BasisDashboardComponent } from './features/basis/dashboard/dashboard.component';
import { MerchantDashboardComponent } from './features/merchant/dashboard/dashboard.component';
import { MerchantListComponent } from './features/basis/merchants/merchant-list/merchant-list.component';
import { MerchantFormComponent } from './features/basis/merchants/merchant-form/merchant-form.component';
import { MerchantDetailsComponent } from './features/shared/merchant-details/merchant-details.component';
import { AuthInterceptor } from './core/auth.interceptor';
import { MerchantAdminFormComponent } from './features/shared/merchant-admin-form/merchant-admin-form.component';
import { MerchantDetailsDashboardComponent } from './features/shared/merchant-details-dashboard/merchant-details-dashboard.component';

@NgModule({
  declarations: [
    AppComponent,
    LoginComponent,
    LayoutComponent,
    SidebarComponent,
    BasisDashboardComponent,
    MerchantDashboardComponent,
    MerchantListComponent,
    MerchantFormComponent,
    MerchantDetailsComponent,
    MerchantAdminFormComponent,
    MerchantDetailsDashboardComponent
  ],
  imports: [
    BrowserModule,
    AppRoutingModule,
    HttpClientModule,
    FormsModule,
    ReactiveFormsModule,
    ImageCropperModule
  ],
  providers: [
    { provide: HTTP_INTERCEPTORS, useClass: AuthInterceptor, multi: true }
  ],
  bootstrap: [AppComponent]
})
export class AppModule { }
