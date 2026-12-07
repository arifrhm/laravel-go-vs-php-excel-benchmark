<?php

use Illuminate\Support\Facades\Route;

Route::get('/version', function () {
    return response()->json(['laravel' => app()->version()]);
});
