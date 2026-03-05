import { NgModule } from '@angular/core';
import { RouterModule, Routes } from '@angular/router';
import { LoginComponent } from './features/auth/login/login.component';
import { LayoutComponent } from './layout/layout/layout.component';
import { BasisDashboardComponent } from './features/basis/dashboard/dashboard.component';
import { MerchantDashboardComponent } from './features/merchant/dashboard/dashboard.component';
import { MerchantListComponent } from './features/basis/merchants/merchant-list/merchant-list.component';
import { MerchantFormComponent } from './features/basis/merchants/merchant-form/merchant-form.component';
import { MerchantDetailsComponent } from './features/shared/merchant-details/merchant-details.component';

const routes: Routes = [
  { path: 'login', component: LoginComponent },
  {
    path: 'basis',
    component: LayoutComponent,
    children: [
      { path: '', component: BasisDashboardComponent },
      { path: 'merchants', component: MerchantListComponent },
      { path: 'merchants/new', component: MerchantFormComponent },
      { path: 'merchants/:id', component: MerchantDetailsComponent },
      { path: 'merchants/:id/edit', component: MerchantFormComponent },
      // Other basis routes
    ]
  },
  {
    path: 'merchant',
    component: LayoutComponent,
    children: [
      { path: '', component: MerchantDashboardComponent },
      { path: 'settings', component: MerchantDetailsComponent },
      // Other merchant routes
    ]
  },
  { path: '', redirectTo: '/login', pathMatch: 'full' },
  { path: '**', redirectTo: '/login' }
];

@NgModule({
  imports: [RouterModule.forRoot(routes)],
  exports: [RouterModule]
})
export class AppRoutingModule { }
